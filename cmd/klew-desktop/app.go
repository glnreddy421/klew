package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/glnreddy421/klew/v2/internal/api"
	"github.com/glnreddy421/klew/v2/internal/details"
	"github.com/glnreddy421/klew/v2/internal/engine"
	"github.com/glnreddy421/klew/v2/internal/kube"
	"github.com/glnreddy421/klew/v2/internal/logstream"
	"github.com/glnreddy421/klew/v2/internal/model"
	"github.com/glnreddy421/klew/v2/internal/service"
	"github.com/glnreddy421/klew/v2/internal/version"
)

// bootOptions seeds a window from CLI flags (used when cloning a window).
type bootOptions struct {
	Context    string
	Namespace  string
	Kubeconfig string
}

// OpenWindowOptions opens a new Klew process/window (iTerm/Warp-style clone).
// Empty fields inherit from the current window's cluster state.
type OpenWindowOptions struct {
	Context    string `json:"context"`
	Namespace  string `json:"namespace"`
	Kubeconfig string `json:"kubeconfig"`
}

// App exposes the shared investigation backend to the React frontend.
type App struct {
	ctx context.Context
	mu  sync.Mutex
	svc *service.Service

	boot    bootOptions
	cluster kube.ClusterState

	terminals *terminalManager

	watchCancel context.CancelFunc
	rootCancel  context.CancelFunc

	catalogWatchMu     sync.Mutex
	catalogWatchCancel context.CancelFunc
	catalogWatchKey    string

	lastUIEmit    time.Time
	uiEmitPending *time.Timer

	lastCatalogEmit    time.Time
	catalogEmitPending *time.Timer

	history    *eventHistory
	historyErr string

	logStreamMu sync.Mutex
	logStreams  map[string]*logstream.Session
	// logStreamContexts maps a stream ID to the kube context it was started in.
	logStreamContexts map[string]string
	logStreamSeq      int
	logStreamClient   *kube.Client

	updates updater
}

func NewApp(boot bootOptions) *App { return &App{boot: boot} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Extension load errors also appear in each investigation's warnings.
	engine.SetRegistry(engine.LoadConfiguredExtensions())
	if a.boot.Kubeconfig != "" {
		a.cluster.KubeconfigPath = a.boot.Kubeconfig
	}
	if snapshot, err := kube.LoadKubeConfigSnapshot(a.cluster.KubeconfigPath); err == nil {
		a.cluster = snapshot
	}
	a.cluster = kube.PreserveClusterPickerOnSyncError(a.cluster, a.refreshCluster(a.boot.Context, a.boot.Namespace))
	a.startEventHistory()
	a.updateWindowTitle()
	a.emitCluster()
}

func (a *App) shutdown(context.Context) {
	a.stopCatalogEntityWatch()
	a.stopAllLogStreams()
	a.stopInvestigation()
	if a.terminals != nil {
		a.terminals.closeAll()
	}
	a.stopEventHistory()
}

func (a *App) refreshCluster(contextName, namespace string) kube.ClusterState {
	if a.ctx == nil {
		a.ctx = context.Background()
	}
	selectedCtx := contextName
	selectedNS := namespace
	if selectedCtx == "" {
		selectedCtx = a.cluster.SelectedContext
	}
	if selectedNS == "" {
		selectedNS = a.cluster.SelectedNamespace
	}
	return kube.RefreshClusterState(a.ctx, a.cluster.KubeconfigPath, selectedCtx, selectedNS)
}

func (a *App) invalidateClusterStatusCache() {
	a.mu.Lock()
	path := a.cluster.KubeconfigPath
	ctxName := a.cluster.SelectedContext
	if ctxName == "" {
		ctxName = a.cluster.CurrentContext
	}
	a.mu.Unlock()
	if ctxName == "" {
		return
	}
	client, err := kube.NewFromFlags(path, ctxName, "")
	if err != nil {
		return
	}
	kube.InvalidateClusterStatus(path, client)
}

func (a *App) emitCluster() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	st := a.cluster
	a.mu.Unlock()
	a.updateWindowTitle()
	a.syncHistoryActive()
	runtime.EventsEmit(a.ctx, "cluster", st)
}

func (a *App) updateWindowTitle() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	ctxName := a.cluster.SelectedContext
	if ctxName == "" {
		ctxName = a.cluster.CurrentContext
	}
	ns := a.cluster.SelectedNamespace
	a.mu.Unlock()

	title := "Klew"
	switch {
	case ctxName != "" && ns != "":
		title = fmt.Sprintf("Klew — %s / %s", ctxName, ns)
	case ctxName != "":
		title = fmt.Sprintf("Klew — %s", ctxName)
	}
	runtime.WindowSetTitle(a.ctx, title)
}

// OpenNewWindow spawns a new Klew process for another cluster/context.
// The current window is left unchanged (multi-cluster via multiple windows).
func (a *App) OpenNewWindow(opts OpenWindowOptions) error {
	a.mu.Lock()
	cur := a.cluster
	a.mu.Unlock()

	kubeconfig := opts.Kubeconfig
	if kubeconfig == "" {
		kubeconfig = cur.KubeconfigPath
	}
	contextName := opts.Context
	if contextName == "" {
		contextName = cur.SelectedContext
		if contextName == "" {
			contextName = cur.CurrentContext
		}
	}
	namespace := opts.Namespace
	if namespace == "" && contextName == cur.SelectedContext {
		namespace = cur.SelectedNamespace
	}
	if namespace == "" {
		for _, c := range cur.Contexts {
			if c.Name == contextName {
				namespace = c.Namespace
				break
			}
		}
	}

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable: %w", err)
	}

	args := make([]string, 0, 3)
	if kubeconfig != "" {
		args = append(args, "--kubeconfig="+kubeconfig)
	}
	if contextName != "" {
		args = append(args, "--context="+contextName)
	}
	if namespace != "" {
		args = append(args, "--namespace="+namespace)
	}

	cmd := exec.Command(exe, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open new window: %w", err)
	}
	_ = cmd.Process.Release()
	return nil
}

// GetCluster returns the current context/namespace picker state.
func (a *App) GetCluster() kube.ClusterState {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cluster
}

// GetClusterStatus returns cluster-wide API reachability, version, and node inventory.
func (a *App) GetClusterStatus() kube.ClusterStatus {
	a.mu.Lock()
	path := a.cluster.KubeconfigPath
	ctxName := a.cluster.SelectedContext
	if ctxName == "" {
		ctxName = a.cluster.CurrentContext
	}
	a.mu.Unlock()

	c := a.ctx
	if c == nil {
		c = context.Background()
	}
	return kube.CollectClusterStatus(c, path, ctxName)
}

// SyncCluster reloads kubeconfig from disk and refreshes namespace list.
func (a *App) SyncCluster() kube.ClusterState {
	a.mu.Lock()
	prev := a.cluster
	ctx := prev.SelectedContext
	ns := prev.SelectedNamespace
	a.mu.Unlock()

	st := kube.PreserveClusterPickerOnSyncError(prev, a.refreshCluster(ctx, ns))
	st, moved := a.finishSync(st, ctx, ns)
	if moved {
		return st
	}
	a.invalidateClusterStatusCache()
	a.emitCluster()
	return st
}

// finishSync stores a refreshed state, unless another context was selected
// while it loaded: storing it would then switch back. A namespace selected
// meanwhile is kept. It returns the state in effect and whether the context
// had moved.
func (a *App) finishSync(st kube.ClusterState, contextName, namespace string) (kube.ClusterState, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cluster.SelectedContext != contextName {
		return a.cluster, true
	}
	if a.cluster.SelectedNamespace != namespace {
		st.SelectedNamespace = a.cluster.SelectedNamespace
	}
	a.cluster = st
	return st, false
}

// SelectContext switches the active kube context and reloads namespaces.
func (a *App) SelectContext(contextName string) kube.ClusterState {
	if contextName == "" {
		return a.GetCluster()
	}
	a.mu.Lock()
	defaultNS := ""
	for _, c := range a.cluster.Contexts {
		if c.Name == contextName {
			defaultNS = c.Namespace
			break
		}
	}
	a.mu.Unlock()

	a.mu.Lock()
	prev := a.cluster
	a.mu.Unlock()

	// Log streams keep their own client, so the previous context's tabs keep
	// following while it is parked (see logStreamContexts).
	st := kube.PreserveClusterPickerOnSyncError(prev, a.refreshCluster(contextName, defaultNS))
	a.mu.Lock()
	a.cluster = st
	a.mu.Unlock()
	a.invalidateClusterStatusCache()
	a.emitCluster()
	return st
}

// SelectNamespace updates the investigation namespace boundary.
func (a *App) SelectNamespace(namespace string) kube.ClusterState {
	a.mu.Lock()
	a.cluster.SelectedNamespace = namespace
	st := a.cluster
	a.mu.Unlock()
	a.emitCluster()
	return st
}

// GetObjectDetails returns a kind-aware Kubernetes object inspector payload.
// Works with or without an active investigation (live cluster GET in browse mode).
func (a *App) GetObjectDetails(kind, name, namespace string) (*details.ObjectDetail, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	a.mu.Lock()
	svc := a.svc
	a.mu.Unlock()

	if svc != nil {
		return svc.ObjectDetails(ctx, kind, name, namespace)
	}

	client, ns, err := a.resolveBrowseClient(namespace)
	if err != nil {
		return nil, err
	}
	a.attachHistory(client)
	return details.Build(ctx, &details.Request{
		Client:   client,
		Snapshot: model.EvidenceBundle{},
		State:    model.InvestigationState{},
		Ref: model.ObjectRef{
			Kind:      kind,
			Name:      name,
			Namespace: ns,
		},
	})
}

func (a *App) resolveBrowseClient(namespace string) (*kube.Client, string, error) {
	a.mu.Lock()
	cluster := a.cluster
	a.mu.Unlock()

	kcfg := cluster.KubeconfigPath
	ctxName := cluster.SelectedContext
	if ctxName == "" {
		ctxName = cluster.CurrentContext
	}
	ns := namespace
	if ns == "" {
		ns = cluster.SelectedNamespace
	}

	client, err := kube.NewFromFlags(kcfg, ctxName, ns)
	if err != nil {
		return nil, "", err
	}
	if ns == "" {
		ns = client.Namespace
		if ns == "" {
			ns = client.ContextNamespace
		}
	}
	return client, ns, nil
}

// GetView returns the current investigation snapshot for the UI.
func (a *App) GetView() api.View {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.svc == nil {
		return api.View{}
	}
	return a.svc.View()
}

// DiscoverOptions configures pre-flight match discovery before investigation.
type DiscoverOptions struct {
	Query         string   `json:"query"`
	Namespace     string   `json:"namespace"`
	AllNamespaces bool     `json:"allNamespaces"`
	Namespaces    []string `json:"namespaces"`
	Kubeconfig    string   `json:"kubeconfig"`
	Context       string   `json:"context"`
}

func discoverScopeFromOptions(opts DiscoverOptions, fallbackNS string) model.NamespaceScope {
	if opts.AllNamespaces {
		return model.NamespaceScope{AllNamespaces: true}
	}
	if len(opts.Namespaces) > 1 {
		return model.NamespaceScope{Namespaces: append([]string(nil), opts.Namespaces...), Primary: opts.Namespaces[0]}
	}
	if len(opts.Namespaces) == 1 {
		return model.NamespaceScope{Primary: opts.Namespaces[0], Namespaces: []string{opts.Namespaces[0]}}
	}
	ns := opts.Namespace
	if ns == "" {
		ns = fallbackNS
	}
	return model.NamespaceScope{Primary: ns, Namespaces: []string{ns}}
}

// DiscoverMatches finds resources matching the query across the selected scope.
// InvestigableTypes lists the resource types Investigate can target, from
// the engine's collectors (built-in and user extensions). The Resources view
// marks these and explains why the others cannot be investigated.
func (a *App) InvestigableTypes() []model.InvestigableType {
	return engine.InvestigableTypes()
}

// InvestigationTargets lists what Investigate mode can target in one
// namespace, grouped by kind, from the engine's collectors (built-in and
// user extensions).
func (a *App) InvestigationTargets(opts DiscoverOptions) (model.TargetList, error) {
	if a.ctx == nil {
		a.ctx = context.Background()
	}
	a.mu.Lock()
	cluster := a.cluster
	a.mu.Unlock()
	kcfg, ctxName, ns := opts.Kubeconfig, opts.Context, opts.Namespace
	if kcfg == "" {
		kcfg = cluster.KubeconfigPath
	}
	if ctxName == "" {
		ctxName = cluster.SelectedContext
	}
	if ns == "" {
		return model.TargetList{Groups: []model.TargetGroup{}}, fmt.Errorf("pick a namespace to list investigation targets")
	}
	client, err := kube.NewFromFlags(kcfg, ctxName, ns)
	if err != nil {
		return model.TargetList{Groups: []model.TargetGroup{}}, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	return engine.TargetGroups(ctx, client, ns), nil
}

func (a *App) DiscoverMatches(opts DiscoverOptions) ([]model.MatchedObject, error) {
	if a.ctx == nil {
		a.ctx = context.Background()
	}

	kcfg := opts.Kubeconfig
	ctxName := opts.Context
	ns := opts.Namespace
	allowEmptyNS := opts.AllNamespaces || len(opts.Namespaces) > 1
	if kcfg == "" || ctxName == "" || (ns == "" && !allowEmptyNS) {
		a.mu.Lock()
		cluster := a.cluster
		a.mu.Unlock()
		if kcfg == "" {
			kcfg = cluster.KubeconfigPath
		}
		if ctxName == "" {
			ctxName = cluster.SelectedContext
		}
		if ns == "" && !allowEmptyNS {
			ns = cluster.SelectedNamespace
		}
	}

	client, err := kube.NewFromFlags(kcfg, ctxName, ns)
	if err != nil {
		return nil, err
	}
	if ns == "" && !allowEmptyNS {
		ns = client.Namespace
		if ns == "" {
			ns = client.ContextNamespace
		}
	}
	scope := discoverScopeFromOptions(opts, ns)
	matches, err := kube.DiscoverMatches(a.ctx, client, scope, opts.Query)
	if matches == nil {
		matches = []model.MatchedObject{}
	}
	return matches, err
}

// CatalogOptions configures dynamic resource catalog discovery.
type CatalogOptions struct {
	Namespace        string   `json:"namespace"`
	AllNamespaces    bool     `json:"allNamespaces"`
	Namespaces       []string `json:"namespaces"`
	Kubeconfig       string   `json:"kubeconfig"`
	Context          string   `json:"context"`
	IncludeCounts    bool     `json:"includeCounts"`
	CountResourceIds []string `json:"countResourceIds"`
	Refresh          bool     `json:"refresh"`
}

func (a *App) resolveCatalogClient(opts CatalogOptions) (*kube.Client, string, error) {
	if a.ctx == nil {
		a.ctx = context.Background()
	}
	kcfg := opts.Kubeconfig
	ctxName := opts.Context
	ns := opts.Namespace
	allowEmptyNS := opts.AllNamespaces || len(opts.Namespaces) > 1
	if kcfg == "" || ctxName == "" || (ns == "" && !allowEmptyNS) {
		a.mu.Lock()
		cluster := a.cluster
		a.mu.Unlock()
		if kcfg == "" {
			kcfg = cluster.KubeconfigPath
		}
		if ctxName == "" {
			ctxName = cluster.SelectedContext
		}
		if ns == "" && !allowEmptyNS {
			ns = cluster.SelectedNamespace
		}
	}
	client, err := kube.NewFromFlags(kcfg, ctxName, ns)
	if err != nil {
		return nil, "", err
	}
	if ns == "" && !allowEmptyNS {
		ns = client.Namespace
		if ns == "" {
			ns = client.ContextNamespace
		}
	}
	return client, ns, nil
}

// GetResourceCatalog returns a discovery-driven, RBAC-aware resource catalog.
func (a *App) GetResourceCatalog(opts CatalogOptions) (model.ResourceCatalog, error) {
	client, ns, err := a.resolveCatalogClient(opts)
	if err != nil {
		return model.ResourceCatalog{}, err
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	catalogNS := ns
	switch {
	case opts.AllNamespaces:
		catalogNS = ""
	case len(opts.Namespaces) == 1:
		catalogNS = opts.Namespaces[0]
	case len(opts.Namespaces) > 1:
		catalogNS = ""
	}
	countIDs := opts.CountResourceIds
	if opts.Refresh {
		return kube.RefreshResourceCatalog(ctx, client, catalogNS, opts.IncludeCounts, opts.AllNamespaces, opts.Namespaces, countIDs)
	}
	return kube.BuildResourceCatalog(ctx, client, catalogNS, opts.IncludeCounts, opts.AllNamespaces, opts.Namespaces, countIDs)
}

// RefreshResourceCatalog invalidates cached discovery/auth and rebuilds the catalog.
func (a *App) RefreshResourceCatalog(opts CatalogOptions) (model.ResourceCatalog, error) {
	opts.Refresh = true
	return a.GetResourceCatalog(opts)
}

// ListCatalogEntitiesOptions configures lazy entity listing for a resource GVR.
type ListCatalogEntitiesOptions struct {
	ResourceID    string   `json:"resourceId"`
	Namespace     string   `json:"namespace"`
	AllNamespaces bool     `json:"allNamespaces"`
	Namespaces    []string `json:"namespaces"`
	ClusterScoped bool     `json:"clusterScoped"`
	Kubeconfig    string   `json:"kubeconfig"`
	Context       string   `json:"context"`
}

// ListCatalogEntities returns lightweight entities for a selected catalog resource.
func (a *App) ListCatalogEntities(opts ListCatalogEntitiesOptions) (model.CatalogEntityList, error) {
	client, ns, err := a.resolveCatalogClient(CatalogOptions{
		Namespace:     opts.Namespace,
		AllNamespaces: opts.AllNamespaces,
		Namespaces:    opts.Namespaces,
		Kubeconfig:    opts.Kubeconfig,
		Context:       opts.Context,
	})
	if err != nil {
		return model.CatalogEntityList{AccessState: model.ResourceAccessError, Error: err.Error()}, err
	}
	if opts.ResourceID == "" {
		return model.CatalogEntityList{AccessState: model.ResourceAccessError, Error: "resourceId is required"}, fmt.Errorf("resourceId is required")
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	listNS := ns
	switch {
	case opts.Namespace != "":
		listNS = opts.Namespace
	case len(opts.Namespaces) == 1:
		listNS = opts.Namespaces[0]
	case opts.AllNamespaces || len(opts.Namespaces) > 1:
		listNS = ""
	}
	if opts.ClusterScoped {
		listNS = ""
	}
	return kube.ListCatalogEntities(ctx, client, opts.ResourceID, kube.CatalogEntityScope{
		Namespace:     listNS,
		AllNamespaces: opts.AllNamespaces,
		Namespaces:    opts.Namespaces,
		ClusterScoped: opts.ClusterScoped,
	})
}

// RecentWarningsOptions selects the browse scope for ListRecentWarnings.
type RecentWarningsOptions struct {
	Namespace     string   `json:"namespace"`
	AllNamespaces bool     `json:"allNamespaces"`
	Namespaces    []string `json:"namespaces"`
	Kubeconfig    string   `json:"kubeconfig"`
	Context       string   `json:"context"`
}

// ListRecentWarnings returns the newest Warning events in the browse scope
// for the Workloads overview. Read-only: it lists events and nothing else.
func (a *App) ListRecentWarnings(opts RecentWarningsOptions) (kube.RecentWarnings, error) {
	client, ns, err := a.resolveCatalogClient(CatalogOptions{
		Namespace:     opts.Namespace,
		AllNamespaces: opts.AllNamespaces,
		Namespaces:    opts.Namespaces,
		Kubeconfig:    opts.Kubeconfig,
		Context:       opts.Context,
	})
	if err != nil {
		return kube.RecentWarnings{AccessState: model.ResourceAccessError, Error: err.Error()}, err
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	var namespaces []string
	switch {
	case opts.AllNamespaces:
		namespaces = []string{""}
	case len(opts.Namespaces) > 0:
		namespaces = opts.Namespaces
	case opts.Namespace != "":
		namespaces = []string{opts.Namespace}
	default:
		namespaces = []string{ns}
	}
	return kube.ListRecentWarnings(ctx, client, namespaces, kube.RecentWarningsLimit)
}

// CatalogEntityWatchPayload is pushed to the frontend on catalog:entities events.
type CatalogEntityWatchPayload struct {
	WatchKey    string                `json:"watchKey"`
	ResourceID  string                `json:"resourceId"`
	Entities    []model.CatalogEntity `json:"entities"`
	AccessState string                `json:"accessState"`
	Error       string                `json:"error,omitempty"`
	UpdatedAt   int64                 `json:"updatedAt"`
	Live        bool                  `json:"live"`
}

// StartCatalogEntityWatchOptions configures a live entity list watch for browse mode.
type StartCatalogEntityWatchOptions struct {
	ListCatalogEntitiesOptions
	WatchKey string `json:"watchKey"`
}

// StartCatalogEntityWatch streams entity list updates for the selected catalog kind.
// Wide scopes poll periodically; single-namespace scopes use a Kubernetes watch with debounced relist.
func (a *App) StartCatalogEntityWatch(opts StartCatalogEntityWatchOptions) error {
	if strings.TrimSpace(opts.WatchKey) == "" {
		return fmt.Errorf("watchKey is required")
	}
	if strings.TrimSpace(opts.ResourceID) == "" {
		return fmt.Errorf("resourceId is required")
	}
	client, ns, err := a.resolveCatalogClient(CatalogOptions{
		Namespace:     opts.Namespace,
		AllNamespaces: opts.AllNamespaces,
		Namespaces:    opts.Namespaces,
		Kubeconfig:    opts.Kubeconfig,
		Context:       opts.Context,
	})
	if err != nil {
		return err
	}

	listNS := ns
	switch {
	case opts.Namespace != "":
		listNS = opts.Namespace
	case len(opts.Namespaces) == 1:
		listNS = opts.Namespaces[0]
	case opts.AllNamespaces || len(opts.Namespaces) > 1:
		listNS = ""
	}
	if opts.ClusterScoped {
		listNS = ""
	}
	scope := kube.CatalogEntityScope{
		Namespace:     listNS,
		AllNamespaces: opts.AllNamespaces,
		Namespaces:    opts.Namespaces,
		ClusterScoped: opts.ClusterScoped,
	}

	a.stopCatalogEntityWatch()
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	watchCtx, cancel := context.WithCancel(ctx)

	a.catalogWatchMu.Lock()
	a.catalogWatchCancel = cancel
	a.catalogWatchKey = opts.WatchKey
	a.catalogWatchMu.Unlock()

	go func() {
		kube.RunCatalogEntityWatch(watchCtx, client, opts.ResourceID, scope, func(list model.CatalogEntityList, live bool) {
			if watchCtx.Err() != nil {
				return
			}
			a.emitCatalogEntities(opts.WatchKey, opts.ResourceID, list, live)
		})
	}()
	return nil
}

// StopCatalogEntityWatch cancels the active browse entity watch/poll session.
func (a *App) StopCatalogEntityWatch() {
	a.stopCatalogEntityWatch()
}

func (a *App) stopCatalogEntityWatch() {
	a.catalogWatchMu.Lock()
	cancel := a.catalogWatchCancel
	pending := a.catalogEmitPending
	a.catalogWatchCancel = nil
	a.catalogWatchKey = ""
	a.catalogEmitPending = nil
	a.catalogWatchMu.Unlock()
	if pending != nil {
		pending.Stop()
	}
	if cancel != nil {
		cancel()
	}
}

func (a *App) emitCatalogEntities(watchKey, resourceID string, list model.CatalogEntityList, live bool) {
	if a.ctx == nil {
		return
	}
	payload := CatalogEntityWatchPayload{
		WatchKey:    watchKey,
		ResourceID:  resourceID,
		Entities:    list.Entities,
		AccessState: string(list.AccessState),
		Error:       list.Error,
		UpdatedAt:   time.Now().UnixMilli(),
		Live:        live,
	}
	a.catalogWatchMu.Lock()
	now := time.Now()
	if !a.lastCatalogEmit.IsZero() && now.Sub(a.lastCatalogEmit) < 300*time.Millisecond {
		if a.catalogEmitPending == nil {
			delay := 300*time.Millisecond - now.Sub(a.lastCatalogEmit)
			p := payload
			a.catalogEmitPending = time.AfterFunc(delay, func() {
				a.catalogWatchMu.Lock()
				a.catalogEmitPending = nil
				a.catalogWatchMu.Unlock()
				a.emitCatalogEntitiesNow(p)
			})
		}
		a.catalogWatchMu.Unlock()
		return
	}
	a.catalogWatchMu.Unlock()
	a.emitCatalogEntitiesNow(payload)
}

func (a *App) emitCatalogEntitiesNow(payload CatalogEntityWatchPayload) {
	if a.ctx == nil {
		return
	}
	a.catalogWatchMu.Lock()
	a.lastCatalogEmit = time.Now()
	a.catalogWatchMu.Unlock()
	runtime.EventsEmit(a.ctx, "catalog:entities", payload)
}

// GetBrowseMetricsOptions configures scope-level CPU/memory usage from metrics-server.
type GetBrowseMetricsOptions struct {
	Namespace     string   `json:"namespace"`
	AllNamespaces bool     `json:"allNamespaces"`
	Namespaces    []string `json:"namespaces"`
	Kubeconfig    string   `json:"kubeconfig"`
	Context       string   `json:"context"`
}

// GetBrowseMetrics returns aggregated live pod usage for the browse scope.
func (a *App) GetBrowseMetrics(opts GetBrowseMetricsOptions) (kube.BrowseMetricsResult, error) {
	client, ns, err := a.resolveCatalogClient(CatalogOptions{
		Namespace:     opts.Namespace,
		AllNamespaces: opts.AllNamespaces,
		Namespaces:    opts.Namespaces,
		Kubeconfig:    opts.Kubeconfig,
		Context:       opts.Context,
	})
	if err != nil {
		return kube.BrowseMetricsResult{}, err
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	listNS := ns
	switch {
	case opts.Namespace != "":
		listNS = opts.Namespace
	case len(opts.Namespaces) == 1:
		listNS = opts.Namespaces[0]
	case opts.AllNamespaces || len(opts.Namespaces) > 1:
		listNS = ""
	}
	return kube.CollectBrowseMetrics(ctx, client, kube.CatalogEntityScope{
		Namespace:     listNS,
		AllNamespaces: opts.AllNamespaces,
		Namespaces:    opts.Namespaces,
	}), nil
}

// ResourceManifestOptions configures read-only kubectl get -o yaml for the inspector.
type ResourceManifestOptions struct {
	ResourceID    string `json:"resourceId"`
	Kind          string `json:"kind"`
	Name          string `json:"name"`
	Namespace     string `json:"namespace"`
	ClusterScoped bool   `json:"clusterScoped"`
	Kubeconfig    string `json:"kubeconfig"`
	Context       string `json:"context"`
}

// GetResourceManifest returns kubectl get -o yaml output for a selected object.
func (a *App) GetResourceManifest(opts ResourceManifestOptions) (kube.ResourceManifest, error) {
	if strings.TrimSpace(opts.Name) == "" {
		return kube.ResourceManifest{}, fmt.Errorf("name is required")
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	a.mu.Lock()
	cluster := a.cluster
	a.mu.Unlock()

	kcfg := strings.TrimSpace(opts.Kubeconfig)
	ctxName := strings.TrimSpace(opts.Context)
	if kcfg == "" {
		kcfg = cluster.KubeconfigPath
	}
	if ctxName == "" {
		ctxName = cluster.SelectedContext
		if ctxName == "" {
			ctxName = cluster.CurrentContext
		}
	}

	clusterVersion := a.activeClusterVersion()
	return kube.GetResourceManifest(ctx, kube.ResourceManifestRequest{
		KubeconfigPath: kcfg,
		Context:        ctxName,
		ClusterVersion: clusterVersion,
		ResourceID:     strings.TrimSpace(opts.ResourceID),
		Kind:           strings.TrimSpace(opts.Kind),
		Name:           strings.TrimSpace(opts.Name),
		Namespace:      strings.TrimSpace(opts.Namespace),
		ClusterScoped:  opts.ClusterScoped,
	})
}

// StartOptions configures a live investigation from the desktop UI.
type StartOptions struct {
	Query                   string `json:"query"`
	Namespace               string `json:"namespace"`
	Kubeconfig              string `json:"kubeconfig"`
	Context                 string `json:"context"`
	Tail                    int    `json:"tail"`
	RefreshSec              int    `json:"refreshSec"`
	WindowSec               int    `json:"windowSec"`
	AutoRefresh             *bool  `json:"autoRefresh"`
	UseMetricsServer        *bool  `json:"useMetricsServer"`
	CheckAdmissionPerimeter *bool  `json:"checkAdmissionPerimeter"`
	// NoLogs investigates without reading container logs.
	NoLogs bool `json:"noLogs"`
}

// StartInvestigation begins live cluster collection.
func (a *App) StartInvestigation(opts StartOptions) error {
	a.stopInvestigation()

	if opts.Tail <= 0 {
		opts.Tail = 200
	}
	refresh := time.Duration(opts.RefreshSec) * time.Second
	if refresh <= 0 {
		refresh = 10 * time.Second
	}
	window := time.Duration(opts.WindowSec) * time.Second
	if window <= 0 {
		window = 15 * time.Minute
	}
	autoRefresh := true
	if opts.AutoRefresh != nil {
		autoRefresh = *opts.AutoRefresh
	}
	disableMetrics := false
	if opts.UseMetricsServer != nil {
		disableMetrics = !*opts.UseMetricsServer
	}
	checkAdmission := false
	if opts.CheckAdmissionPerimeter != nil {
		checkAdmission = *opts.CheckAdmissionPerimeter
	}

	rootCtx, rootCancel := context.WithCancel(a.ctx)
	watchCtx, watchCancel := context.WithCancel(rootCtx)

	a.mu.Lock()
	a.rootCancel = rootCancel
	a.watchCancel = watchCancel
	a.mu.Unlock()

	kcfg := opts.Kubeconfig
	if kcfg == "" {
		a.mu.Lock()
		cluster := a.cluster
		a.mu.Unlock()
		kcfg = cluster.KubeconfigPath
	}
	ctxName := opts.Context
	if ctxName == "" {
		a.mu.Lock()
		cluster := a.cluster
		a.mu.Unlock()
		ctxName = cluster.SelectedContext
	}
	ns := opts.Namespace
	if ns == "" {
		a.mu.Lock()
		cluster := a.cluster
		a.mu.Unlock()
		ns = cluster.SelectedNamespace
	}

	client, err := kube.NewFromFlags(kcfg, ctxName, ns)
	if err != nil {
		a.stopInvestigation()
		return err
	}
	a.attachHistory(client)
	if ns == "" {
		ns = client.ContextNamespace
		if ns == "" {
			ns = client.Namespace
		}
	}
	svc, err := service.Start(rootCtx, client, engine.LiveOptions{
		Query:                   opts.Query,
		Namespace:               ns,
		Tail:                    opts.Tail,
		PollEvery:               refresh,
		Window:                  window,
		AutoRefresh:             autoRefresh,
		DisableMetrics:          disableMetrics,
		CheckAdmissionPerimeter: checkAdmission,
		NoLogs:                  opts.NoLogs,
	})
	if err != nil {
		a.stopInvestigation()
		return err
	}
	a.mu.Lock()
	a.svc = svc
	a.mu.Unlock()
	go a.watchLoop(watchCtx)
	return nil
}

// StopInvestigation ends the active live session.
func (a *App) StopInvestigation() {
	a.stopInvestigation()
}

func (a *App) stopInvestigation() {
	a.mu.Lock()
	watchCancel := a.watchCancel
	rootCancel := a.rootCancel
	svc := a.svc
	pending := a.uiEmitPending
	a.watchCancel = nil
	a.rootCancel = nil
	a.svc = nil
	a.uiEmitPending = nil
	a.mu.Unlock()

	if pending != nil {
		pending.Stop()
	}
	if watchCancel != nil {
		watchCancel()
	}
	if svc != nil {
		svc.Stop()
	}
	if rootCancel != nil {
		rootCancel()
	}
}

func (a *App) watchLoop(ctx context.Context) {
	a.emitState()
	a.mu.Lock()
	svc := a.svc
	a.mu.Unlock()
	if svc == nil {
		return
	}
	svc.Watch(ctx, func(_ model.InvestigationState) {
		a.emitState()
	})
}

func (a *App) emitState() {
	if a.ctx == nil {
		return
	}
	// CapState + Wails JSON is relatively expensive; never emit denser than ~3/sec.
	a.mu.Lock()
	now := time.Now()
	if !a.lastUIEmit.IsZero() && now.Sub(a.lastUIEmit) < 350*time.Millisecond {
		if a.uiEmitPending == nil {
			delay := 350*time.Millisecond - now.Sub(a.lastUIEmit)
			a.uiEmitPending = time.AfterFunc(delay, func() {
				a.mu.Lock()
				a.uiEmitPending = nil
				a.mu.Unlock()
				a.emitStateNow()
			})
		}
		a.mu.Unlock()
		return
	}
	a.mu.Unlock()
	a.emitStateNow()
}

func (a *App) emitStateNow() {
	if a.ctx == nil {
		return
	}
	view := a.GetView()
	a.mu.Lock()
	a.lastUIEmit = time.Now()
	a.mu.Unlock()
	runtime.EventsEmit(a.ctx, "state", view)
}

// SetAutoRefresh toggles snapshot refresh during a live session.
func (a *App) SetAutoRefresh(enabled bool) {
	a.mu.Lock()
	svc := a.svc
	a.mu.Unlock()
	if svc != nil {
		svc.SetAutoRefresh(enabled)
	}
}

// RefreshInvestigation re-collects workload snapshot for the active live session.
func (a *App) RefreshInvestigation() error {
	a.mu.Lock()
	svc := a.svc
	a.mu.Unlock()
	if svc == nil {
		return fmt.Errorf("no active investigation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := svc.RefreshSnapshot(ctx); err != nil {
		return err
	}
	a.emitStateNow()
	return nil
}

// SetPollEverySec changes the snapshot refresh interval for the active session.
func (a *App) SetPollEverySec(sec int) {
	if sec <= 0 {
		return
	}
	a.mu.Lock()
	svc := a.svc
	a.mu.Unlock()
	if svc != nil {
		svc.SetPollEvery(time.Duration(sec) * time.Second)
	}
}

// OpenKubeconfigDir opens the default kubeconfig directory in the system browser.
func (a *App) OpenKubeconfigDir() {
	home, err := os.UserHomeDir()
	if err != nil || a.ctx == nil {
		return
	}
	runtime.BrowserOpenURL(a.ctx, "file://"+home+"/.kube")
}

// SetKubeconfigPath updates the kubeconfig path and refreshes cluster state.
// Empty path clears the override so RefreshClusterState uses default resolution.
func (a *App) SetKubeconfigPath(path string) kube.ClusterState {
	a.mu.Lock()
	pathChanged := a.cluster.KubeconfigPath != path
	a.cluster.KubeconfigPath = path
	prev := a.cluster
	ctxName := prev.SelectedContext
	ns := prev.SelectedNamespace
	a.mu.Unlock()

	// Open log streams follow clusters of the old kubeconfig, and a context of
	// the same name in the new file may be a different cluster; end them.
	if pathChanged {
		a.stopAllLogStreams()
	}
	st := kube.PreserveClusterPickerOnSyncError(prev, a.refreshCluster(ctxName, ns))
	a.mu.Lock()
	a.cluster = st
	a.mu.Unlock()
	// Restarting splits coverage sessions, so only do it when clients change.
	if m := a.historyManager(); m != nil && pathChanged {
		m.Restart()
	}
	a.emitCluster()
	return st
}

// GetAppInfo returns Klew build metadata for Settings / About.
func (a *App) GetAppInfo() version.Info {
	return version.Get()
}

// GetKubectlInfo returns the active kubectl binary and bundled/system paths.
func (a *App) GetKubectlInfo() kube.KubectlInfo {
	return kube.GetKubectlInfo(a.activeClusterVersion())
}

// GetNetworkProxy returns active HTTP(S) proxy settings for Kubernetes API traffic.
func (a *App) GetNetworkProxy() kube.NetworkProxyOptions {
	return kube.GetNetworkProxy()
}

// SetNetworkProxy applies HTTP(S) proxy settings and refreshes cluster reachability caches.
func (a *App) SetNetworkProxy(httpProxy, httpsProxy, noProxy string) kube.NetworkProxyOptions {
	prev := kube.GetNetworkProxy()
	opts := kube.SetNetworkProxy(httpProxy, httpsProxy, noProxy)
	a.invalidateClusterStatusCache()
	// The UI re-applies saved proxy settings on every launch; restart recorders
	// only when the proxy actually changes.
	if m := a.historyManager(); m != nil && opts != prev {
		m.Restart()
	}
	return opts
}

// SetKubectlOptions configures bundled vs custom kubectl for subprocesses and the terminal.
func (a *App) SetKubectlOptions(useBundled bool, customPath string, matchClusterKubectl bool) kube.KubectlInfo {
	kube.SetKubectlOptions(useBundled, customPath, matchClusterKubectl)

	a.mu.Lock()
	prev := a.cluster
	ctxName := prev.SelectedContext
	ns := prev.SelectedNamespace
	a.mu.Unlock()

	st := kube.PreserveClusterPickerOnSyncError(prev, a.refreshCluster(ctxName, ns))
	a.mu.Lock()
	a.cluster = st
	a.mu.Unlock()
	a.invalidateClusterStatusCache()
	a.emitCluster()
	return kube.GetKubectlInfo(a.activeClusterVersion())
}

func (a *App) activeClusterVersion() string {
	a.mu.Lock()
	path := a.cluster.KubeconfigPath
	ctxName := a.cluster.SelectedContext
	if ctxName == "" {
		ctxName = a.cluster.CurrentContext
	}
	a.mu.Unlock()
	if ctxName == "" {
		return ""
	}
	c := a.ctx
	if c == nil {
		c = context.Background()
	}
	st := kube.CollectClusterStatus(c, path, ctxName)
	return st.KubernetesVersion
}
