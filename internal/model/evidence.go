package model

import (
	"strings"
	"time"
)

// VerdictStatus is the overall workload health classification.
type VerdictStatus string

const (
	VerdictHealthy  VerdictStatus = "healthy"
	VerdictWarning  VerdictStatus = "warning"
	VerdictCritical VerdictStatus = "critical"
	VerdictUnknown  VerdictStatus = "unknown"
)

// Severity for timeline events and signals.
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// EventSeverity tempers a severity derived from an event's reason with the
// event's own type: a Normal event (Created, Scheduled, Pulled, Killing …)
// whose reason names no failure is information, not a warning.
func EventSeverity(eventType string, fromReason Severity) Severity {
	if eventType == "Normal" && fromReason == SeverityWarning {
		return SeverityInfo
	}
	return fromReason
}

// KubeContext captures cluster identity at collection time.
type KubeContext struct {
	Context   string `json:"context"`
	Cluster   string `json:"cluster"`
	User      string `json:"user"`
	Namespace string `json:"namespace"`
}

// PermissionCheck records RBAC probe results.
type PermissionCheck struct {
	Group     string `json:"group,omitempty"`
	Resource  string `json:"resource"`
	Verb      string `json:"verb"`
	Namespace string `json:"namespace,omitempty"`
	Allowed   bool   `json:"allowed"`
	// Error is set when the review could not run: access is unknown, not denied.
	Error string `json:"error,omitempty"`
}

// ObjectRef is a lightweight Kubernetes object reference.
type ObjectRef struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
	UID       string `json:"uid,omitempty"`
}

// MatchedObject is a query match result.
type MatchedObject struct {
	Ref     ObjectRef `json:"ref"`
	MatchBy string    `json:"matchBy"` // name, label, owner
	Score   float64   `json:"score"`
}

// WorkloadSummary describes a primary investigation target.
type WorkloadSummary struct {
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Namespace   string   `json:"namespace"`
	UID         string   `json:"uid,omitempty"`
	Replicas    int32    `json:"replicas"`
	Ready       int32    `json:"ready"`
	Available   int32    `json:"available"`
	Updated     int32    `json:"updated"`
	Generation  int64    `json:"generation"`
	ObservedGen int64    `json:"observedGeneration"`
	Selector    string   `json:"selector,omitempty"`
	Conditions  []string `json:"conditions,omitempty"`
	// FailedConditions are conditions that are False, as "Type: Reason: Message".
	FailedConditions []string          `json:"failedConditions,omitempty"`
	Labels           map[string]string `json:"labels,omitempty"`
	Annotations      map[string]string `json:"annotations,omitempty"`
	RootOwner        *ObjectRef        `json:"rootOwner,omitempty"`
	// Strategy is a Deployment's rollout strategy: "Recreate", or
	// "RollingUpdate maxSurge=25% maxUnavailable=25%".
	Strategy string `json:"strategy,omitempty"`
}

// PodSummary is a pod under investigation.
type PodSummary struct {
	Name            string            `json:"name"`
	Namespace       string            `json:"namespace"`
	UID             string            `json:"uid,omitempty"`
	Node            string            `json:"node,omitempty"`
	Phase           string            `json:"phase"`
	Ready           bool              `json:"ready"`
	RestartCount    int32             `json:"restartCount"`
	Containers      []ContainerStatus `json:"containers"`
	OwnerRefs       []ObjectRef       `json:"ownerRefs,omitempty"`
	Labels          map[string]string `json:"labels,omitempty"`
	Annotations     map[string]string `json:"annotations,omitempty"`
	CreatedAt       Timestamp         `json:"createdAt"`
	ConfigMapRefs   []string          `json:"configMapRefs,omitempty"`
	SecretRefs      []string          `json:"secretRefs,omitempty"`
	PVCRefs         []string          `json:"pvcRefs,omitempty"`
	RelatedCRDKinds []string          `json:"relatedCRDKinds,omitempty"`
	// Unschedulable is the scheduler's reason when the pod cannot be placed.
	Unschedulable string `json:"unschedulable,omitempty"`
	// NodeSelector is spec.nodeSelector, e.g. "disktype=ssd"; set only for a
	// pod that cannot be placed.
	NodeSelector string `json:"nodeSelector,omitempty"`
	// ServiceAccount is the pod's service account name.
	ServiceAccount string `json:"serviceAccount,omitempty"`
	// DeleteBy is the pod's deletionTimestamp: when deletion was requested
	// plus the grace period, so the time it should be gone. Empty unless the
	// pod is terminating.
	DeleteBy Timestamp `json:"deleteBy,omitempty"`
	// Finalizers are metadata.finalizers, which hold a deleted pod back.
	Finalizers []string `json:"finalizers,omitempty"`
	// GracePeriodSeconds is spec.terminationGracePeriodSeconds (Kubernetes
	// defaults it to 30).
	GracePeriodSeconds int64 `json:"gracePeriodSeconds,omitempty"`
	// SecretUses says where the pod uses each Secret it names (never values).
	SecretUses []SecretUse `json:"secretUses,omitempty"`
	// Reason and Message are the pod's own status reason and message, set
	// when the kubelet evicts it, e.g. "Evicted" and "The node was low on
	// resource: memory. ...".
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
}

// SecretUse is one place a pod needs a Secret.
type SecretUse struct {
	Secret string `json:"secret"`
	// Use reads like "init container wait-db env DB_PASSWORD (key password)",
	// "volume tls" or "image pull secret".
	Use string `json:"use"`
	// Optional references do not stop the pod when the Secret is missing.
	Optional bool `json:"optional,omitempty"`
}

// ContainerStatus is container-level state.
type ContainerStatus struct {
	PodName string `json:"podName"`
	Name    string `json:"name"`
	// Init marks an init container. A completed init container counts as ready.
	Init         bool       `json:"init,omitempty"`
	Image        string     `json:"image"`
	Ready        bool       `json:"ready"`
	RestartCount int32      `json:"restartCount"`
	State        string     `json:"state"` // running, waiting, terminated
	Reason       string     `json:"reason,omitempty"`
	Message      string     `json:"message,omitempty"`
	ExitCode     int32      `json:"exitCode,omitempty"`
	StartedAt    *Timestamp `json:"startedAt,omitempty"`
	FinishedAt   *Timestamp `json:"finishedAt,omitempty"`
	LastState    string     `json:"lastState,omitempty"`
	LastReason   string     `json:"lastReason,omitempty"`
	LastExitCode int32      `json:"lastExitCode,omitempty"`
	// LastMessage is the container runtime's message when the previous run
	// could not start (StartError, ContainerCannotRun), e.g. a missing
	// executable. It is not application output.
	LastMessage string `json:"lastMessage,omitempty"`
	// LastFinishedAt is when the previous run of the container ended.
	LastFinishedAt *Timestamp `json:"lastFinishedAt,omitempty"`
	RequestsCPU    string     `json:"requestsCPU,omitempty"`
	RequestsMem    string     `json:"requestsMem,omitempty"`
	LimitsCPU      string     `json:"limitsCPU,omitempty"`
	LimitsMem      string     `json:"limitsMem,omitempty"`
	Command        []string   `json:"command,omitempty"`
	Args           []string   `json:"args,omitempty"`
	// Ports are the declared container ports, e.g. "80/TCP".
	Ports []string `json:"ports,omitempty"`
	// PortNames maps each named container port to its number, e.g. "web=8080".
	PortNames []string `json:"portNames,omitempty"`
	// ReadinessProbe and LivenessProbe describe the probe action, e.g. "http-get :8080/healthz".
	ReadinessProbe string `json:"readinessProbe,omitempty"`
	LivenessProbe  string `json:"livenessProbe,omitempty"`
	// PreStop describes the preStop hook, e.g. "sleep 15s" or "exec /drain".
	PreStop string `json:"preStop,omitempty"`
	// PreStopSleepSeconds is how long the preStop hook sleeps, when it is a
	// sleep action or a plain sleep command; 0 when unknown or absent.
	PreStopSleepSeconds int64 `json:"preStopSleepSeconds,omitempty"`
	// Mounts are volume mount paths with their volume, e.g. "/data (data)".
	// The service account token mount is left out.
	Mounts []string `json:"mounts,omitempty"`
	// ReadOnlyRootFS is securityContext.readOnlyRootFilesystem.
	ReadOnlyRootFS bool `json:"readOnlyRootFS,omitempty"`
	// HeapSetting is a runtime heap cap found in the command, args or a
	// literal env value, e.g. "-Xmx2g (JAVA_OPTS)". Only the flag is kept,
	// never the rest of the value.
	HeapSetting string `json:"heapSetting,omitempty"`
	// HeapMi is HeapSetting in MiB, when it is an absolute size.
	HeapMi int64 `json:"heapMi,omitempty"`
	// HeapPercent is a JVM -XX:MaxRAMPercentage, as a share of the limit.
	HeapPercent float64 `json:"heapPercent,omitempty"`
	// MemoryVolumes are mounts of memory-backed emptyDir volumes (tmpfs),
	// e.g. "/cache (cache, sizeLimit 1Gi)". Files written there count against
	// the container's memory limit.
	MemoryVolumes []string `json:"memoryVolumes,omitempty"`
}

// ReplicaSetSummary links rollout generations.
type ReplicaSetSummary struct {
	Name            string    `json:"name"`
	Namespace       string    `json:"namespace"`
	Replicas        int32     `json:"replicas"`
	Ready           int32     `json:"ready"`
	DeploymentOwner string    `json:"deploymentOwner,omitempty"`
	CreatedAt       Timestamp `json:"createdAt"`
	// CreateFailure is the ReplicaFailure condition message when pods cannot be
	// created, e.g. rejected by a LimitRange, ResourceQuota or webhook.
	CreateFailure string `json:"createFailure,omitempty"`
}

// JobSummary is a Job in scope, with its CronJob owner when it has one.
type JobSummary struct {
	Name      string    `json:"name"`
	Namespace string    `json:"namespace"`
	CronJob   string    `json:"cronJob,omitempty"`
	Active    int32     `json:"active"`
	Succeeded int32     `json:"succeeded"`
	Failed    int32     `json:"failed"`
	Complete  bool      `json:"complete,omitempty"`
	CreatedAt Timestamp `json:"createdAt"`
	// FailedReason and FailedMessage come from the Failed condition, e.g. BackoffLimitExceeded.
	FailedReason  string `json:"failedReason,omitempty"`
	FailedMessage string `json:"failedMessage,omitempty"`
}

// KeyList is the key names of one Secret or ConfigMap. Values are never read
// into it.
type KeyList struct {
	Kind      string   `json:"kind"`
	Name      string   `json:"name"`
	Namespace string   `json:"namespace"`
	Keys      []string `json:"keys"`
}

// ServiceSummary includes endpoint readiness.
type ServiceSummary struct {
	Name           string   `json:"name"`
	Namespace      string   `json:"namespace"`
	Type           string   `json:"type"`
	ClusterIP      string   `json:"clusterIP"`
	Selector       string   `json:"selector,omitempty"`
	ReadyEndpoints int      `json:"readyEndpoints"`
	TotalEndpoints int      `json:"totalEndpoints"`
	Ports          []string `json:"ports,omitempty"`
	// TargetPorts are the ports traffic is sent to on the pods, one per
	// entry of Ports: a number, or a named container port.
	TargetPorts []string `json:"targetPorts,omitempty"`
}

// IngressSummary routes traffic to services.
type IngressSummary struct {
	Name      string   `json:"name"`
	Namespace string   `json:"namespace"`
	Hosts     []string `json:"hosts,omitempty"`
	Backends  []string `json:"backends,omitempty"`
	// ClassName is spec.ingressClassName; empty means the default class.
	ClassName string `json:"className,omitempty"`
}

// EventRecord is a normalized Kubernetes event.
type EventRecord struct {
	Timestamp      Timestamp `json:"timestamp"`
	Type           string    `json:"type"`
	Reason         string    `json:"reason"`
	Message        string    `json:"message"`
	Count          int32     `json:"count"`
	Source         string    `json:"source,omitempty"`
	InvolvedObject ObjectRef `json:"involvedObject"`
	// UID is the Event object's metadata.uid (shared by core/v1 and events.k8s.io/v1).
	UID       string    `json:"uid,omitempty"`
	FirstSeen Timestamp `json:"firstSeen,omitempty"`
	LastSeen  Timestamp `json:"lastSeen,omitempty"`
	// Recorded is true when the event came from Klew's local event history.
	Recorded bool `json:"recorded,omitempty"`
}

// LogRecord holds container log text.
type LogRecord struct {
	PodName       string   `json:"podName"`
	ContainerName string   `json:"containerName"`
	Previous      bool     `json:"previous"`
	Lines         []string `json:"lines"`
	// Times holds when the kubelet received each line, one per entry of
	// Lines; zero when unknown. Rules use it to line errors up with events.
	Times       []Timestamp `json:"-"`
	Truncated   bool        `json:"truncated"`
	CollectedAt Timestamp   `json:"collectedAt"`
}

// NodeSummary is node pressure and packing context for scheduled pods.
type NodeSummary struct {
	Name             string   `json:"name"`
	Ready            bool     `json:"ready"`
	MemoryPressure   bool     `json:"memoryPressure"`
	DiskPressure     bool     `json:"diskPressure"`
	PIDPressure      bool     `json:"pidPressure"`
	Unschedulable    bool     `json:"unschedulable"`
	KubeletVersion   string   `json:"kubeletVersion,omitempty"`
	Conditions       []string `json:"conditions,omitempty"`
	AllocatableCPUM  int64    `json:"allocatableCpuMillicores,omitempty"`
	AllocatableMemMi int64    `json:"allocatableMemMi,omitempty"`
	CapacityCPUM     int64    `json:"capacityCpuMillicores,omitempty"`
	CapacityMemMi    int64    `json:"capacityMemMi,omitempty"`
	// Requested* sum container requests of pods on this node (investigation
	// pods plus other pods collected on the same nodes).
	RequestedCPUM  int64 `json:"requestedCpuMillicores,omitempty"`
	RequestedMemMi int64 `json:"requestedMemMi,omitempty"`
	// Usage* is live node usage from metrics-server when available.
	UsageCPUM  int64 `json:"usageCpuMillicores,omitempty"`
	UsageMemMi int64 `json:"usageMemMi,omitempty"`
	// UsageKnown is true when metrics-server returned a NodeMetrics row for
	// this node (usage may still be zero on an idle node).
	UsageKnown bool `json:"usageKnown,omitempty"`
	// PodCount is how many non-terminal pods were summed into Requested*.
	PodCount int `json:"podCount,omitempty"`
}

// HPASummary horizontal pod autoscaler state.
type HPASummary struct {
	Name            string `json:"name"`
	Namespace       string `json:"namespace"`
	TargetKind      string `json:"targetKind"`
	TargetName      string `json:"targetName"`
	MinReplicas     int32  `json:"minReplicas"`
	MaxReplicas     int32  `json:"maxReplicas"`
	CurrentReplicas int32  `json:"currentReplicas"`
	DesiredReplicas int32  `json:"desiredReplicas"`
	AtMax           bool   `json:"atMax"`
}

// ResourceRef is a config/secret/pvc reference.
type ResourceRef struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	UsedBy    string `json:"usedBy,omitempty"`
}

// MetricsSummary holds aggregate resource usage (metrics.k8s.io) when available.
type MetricsSummary struct {
	Available    bool   `json:"available"`
	CPURequestM  int64  `json:"cpuRequestMillicores"`
	CPULimitM    int64  `json:"cpuLimitMillicores"`
	CPUUsageM    int64  `json:"cpuUsageMillicores"`
	MemRequestMi int64  `json:"memRequestMi"`
	MemLimitMi   int64  `json:"memLimitMi"`
	MemUsageMi   int64  `json:"memUsageMi"`
	Note         string `json:"note,omitempty"`
	// Containers is each container's usage from metrics-server, for rules.
	// It is left out of results to keep them compact.
	Containers []ContainerUsage `json:"-"`
}

// ContainerUsage is one container's usage as metrics-server reports it: an
// average over its window, so short bursts do not show.
type ContainerUsage struct {
	Pod        string
	Container  string
	CPUUsageM  int64
	MemUsageMi int64
	// Window is metrics-server's averaging window, e.g. 15s.
	Window string
}

// EvidenceBundle is the collected read-only investigation snapshot.
type EvidenceBundle struct {
	CollectedAt    Timestamp           `json:"collectedAt"`
	KubeContext    KubeContext         `json:"kubeContext"`
	Namespace      string              `json:"namespace"`
	Query          string              `json:"query"`
	MatchedObjects []MatchedObject     `json:"matchedObjects"`
	Workloads      []WorkloadSummary   `json:"workloads"`
	Pods           []PodSummary        `json:"pods"`
	ReplicaSets    []ReplicaSetSummary `json:"replicaSets"`
	Jobs           []JobSummary        `json:"jobs,omitempty"`
	Services       []ServiceSummary    `json:"services"`
	Ingresses      []IngressSummary    `json:"ingresses"`
	Events         []EventRecord       `json:"events"`
	Logs           []LogRecord         `json:"logs"`
	PreviousLogs   []LogRecord         `json:"previousLogs"`
	Nodes          []NodeSummary       `json:"nodes"`
	NodePods       []PodSummary        `json:"nodePods,omitempty"` // co-located pods on investigation node(s)
	HPAs           []HPASummary        `json:"hpas"`
	ConfigRefs     []ResourceRef       `json:"configRefs"`
	SecretRefs     []ResourceRef       `json:"secretRefs"`
	PVCRefs        []ResourceRef       `json:"pvcRefs"`
	// KeyLists holds the key names (never values) of Secrets and ConfigMaps a
	// container could not start on because a key it names is missing.
	KeyLists []KeyList `json:"keyLists,omitempty"`
	// NodeOOMEvents are recent kernel OOM-kill events on the nodes this
	// namespace's pods run on (OOMKilling from node-problem-detector,
	// SystemOOM from the kubelet).
	NodeOOMEvents      []EventRecord              `json:"nodeOOMEvents,omitempty"`
	Permissions        []PermissionCheck          `json:"permissions"`
	Warnings           []string                   `json:"warnings"`
	Metrics            MetricsSummary             `json:"metrics"`
	AdmissionPerimeter *AdmissionPerimeterSummary `json:"admissionPerimeter,omitempty"`
	// EventHistory describes recorded events merged into Events (nil when none).
	EventHistory *EventHistoryCoverage `json:"eventHistory,omitempty"`
	// Coverage records what each collector did: collected, no-permission,
	// not-installed, failed or off.
	Coverage []CollectorStatus `json:"coverage,omitempty"`
	// Target is the exact scope when the investigation names one object; nil
	// means the whole namespace (or a free-text search).
	Target *ScopeTarget `json:"target,omitempty"`
	// WorkloadChanges holds the latest revision change of each in-scope workload.
	WorkloadChanges []WorkloadChangeMarker `json:"workloadChanges,omitempty"`
	// HelmPending lists Helm releases whose latest revision is still
	// pending-install, -upgrade or -rollback.
	HelmPending []HelmReleaseState `json:"helmPending,omitempty"`
	// Resources holds objects listed by generic collectors (built-in ones such
	// as persistentvolumeclaims, and user-defined ones), keyed by collector
	// name. Rules read them; they are not sent to the UI or MCP clients.
	Resources map[string][]map[string]any `json:"-"`
}

// TimeRange is a closed time interval.
type TimeRange struct {
	From Timestamp `json:"from"`
	To   Timestamp `json:"to"`
	// Reason explains a history gap (e.g. "klew_closed"); empty when unknown.
	Reason string `json:"reason,omitempty"`
}

// EventHistoryQuery selects recorded events.
type EventHistoryQuery struct {
	// Namespace filters by event namespace; "" means all namespaces.
	Namespace string
	// Since bounds last_seen; zero means the whole retained history.
	Since time.Time
	// RegardingName limits to events about this object name.
	RegardingName string
	// NamePrefix also matches "<RegardingName>-*" (workload → pods/replicasets).
	NamePrefix bool
	// Type filters by event type ("Warning", "Normal"); "" means all. It applies
	// before Limit, so frequent Normal events cannot push out older Warnings.
	Type string
	// Reasons limits to these event reasons, ignoring case; empty means all.
	// RegardingKind limits to events about this kind, ignoring case. Both
	// apply before Limit, like Type.
	Reasons       []string
	RegardingKind string
	Limit         int
}

// EventHistoryCoverage summarises Klew's local event recording for a cluster.
// History is never complete: Since is when recording began and Gaps are
// periods Klew was not recording.
type EventHistoryCoverage struct {
	Since Timestamp   `json:"since,omitempty"`
	Gaps  []TimeRange `json:"gaps,omitempty"`
	// RecordedEvents counts events that came only from history (no longer in the API).
	RecordedEvents int `json:"recordedEvents,omitempty"`
	// LastRecorded is set when nothing in the range was recorded but the cluster
	// was recorded earlier; it is when that recording ended.
	LastRecorded Timestamp `json:"lastRecorded,omitempty"`
}

// TimelineEvent is a correlated incident timeline entry.
type TimelineEvent struct {
	Timestamp      Timestamp `json:"timestamp"`
	Type           string    `json:"type"`
	Severity       Severity  `json:"severity"`
	SourceKind     string    `json:"sourceKind"`
	SourceName     string    `json:"sourceName"`
	Namespace      string    `json:"namespace"`
	Message        string    `json:"message"`
	Reason         string    `json:"reason,omitempty"`
	InvolvedObject ObjectRef `json:"involvedObject"`
	Confidence     float64   `json:"confidence"`
	EvidenceRefs   []string  `json:"evidenceRefs"`
}

// DrilldownTab returns the tab a future "enter to drill down" action should
// open for this timeline event. Navigation is intentionally not wired yet — this
// prepares the event model so every row already knows where it points.
func (e TimelineEvent) DrilldownTab() string {
	reason := strings.ToLower(e.Reason + " " + e.Message)
	switch {
	case e.Type == "metric":
		return "resources"
	case strings.Contains(reason, "oom") || strings.Contains(reason, "crashloop"):
		return "containers"
	}
	switch e.SourceKind {
	case "Deployment", "ReplicaSet", "Service", "Ingress", "Endpoints", "EndpointSlice", "NetworkPolicy":
		return "graph"
	case "Pod", "Container":
		return "containers"
	case "ConfigMap", "Secret", "PersistentVolumeClaim", "PVC":
		return "objects"
	case "Node":
		return "resources"
	}
	if e.Type == "event" || e.Type == "k8s_event" {
		return "events"
	}
	return "objects"
}

// Signal is scored evidence for verdict generation.
type Signal struct {
	ID         string    `json:"id"`
	Label      string    `json:"label"`
	Severity   Severity  `json:"severity"`
	Strength   string    `json:"strength"`         // strong, medium, weak
	Source     string    `json:"source,omitempty"` // EVENT, LOG, OBJECT, METRIC
	Count      int       `json:"count,omitempty"`
	Score      float64   `json:"score"`
	Confidence float64   `json:"confidence,omitempty"`
	Evidence   string    `json:"evidence"`
	ObjectRef  ObjectRef `json:"objectRef,omitempty"`
}

// Verdict is the deterministic investigation conclusion.
type Verdict struct {
	Status                VerdictStatus `json:"status"`
	LeadingSignal         string        `json:"leadingSignal,omitempty"`
	LikelyTrigger         string        `json:"likelyTrigger"`
	Confidence            float64       `json:"confidence"`
	Summary               string        `json:"summary"`
	StrongSignals         []Signal      `json:"strongSignals"`
	MediumSignals         []Signal      `json:"mediumSignals"`
	WeakSignals           []Signal      `json:"weakSignals"`
	AffectedObjects       []ObjectRef   `json:"affectedObjects"`
	AffectedPods          []string      `json:"affectedPods,omitempty"`
	AffectedServices      []string      `json:"affectedServices,omitempty"`
	RecommendedNextChecks []string      `json:"recommendedNextChecks"`
	MissingDataWarnings   []string      `json:"missingDataWarnings,omitempty"`
}

// GraphNode is a node in the workload relationship graph.
type GraphNode struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Health string `json:"health"` // healthy, warning, critical, unknown
}

// GraphEdge connects Kubernetes objects.
type GraphEdge struct {
	From       string `json:"from"`
	To         string `json:"to"`
	Relation   string `json:"relation"`
	Annotation string `json:"annotation,omitempty"`
}

// WorkloadGraph is the ownership and traffic graph.
type WorkloadGraph struct {
	Nodes           []GraphNode       `json:"nodes"`
	Edges           []GraphEdge       `json:"edges"`
	Health          string            `json:"health"`
	HealthByNode    map[string]string `json:"healthByNode,omitempty"`
	PropagationPath []string          `json:"propagationPath"`
}

// Investigation is bundle + engine output for TUI/CLI.
type Investigation struct {
	Bundle   EvidenceBundle  `json:"bundle"`
	Timeline []TimelineEvent `json:"timeline"`
	Graph    WorkloadGraph   `json:"graph"`
	Verdict  Verdict         `json:"verdict"`
}
