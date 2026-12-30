export namespace api {
	
	export class View {
	    summary: engine.IncidentSummary;
	    confidenceLabel: string;
	    hypothesis: string;
	    hypothesisReasons: string[];
	    hypothesisStatus: string;
	    hypothesisAlternatives: model.Hypothesis[];
	    confidenceTrend: string;
	    causalChain: string[];
	    nextChecks: string[];
	    correlation: string[];
	    signals: model.Signal[];
	    evidence: model.EvidenceEvent[];
	    logPatterns?: model.LogPatterns;
	    watching: number;
	    expectedWatches: number;
	    watchNote: string;
	    hypothesisChanges: number;
	    dropped: number;
	    updatedAt: string;
	    state: model.InvestigationState;
	    graph: render.GraphLayout;
	
	    static createFrom(source: any = {}) {
	        return new View(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summary = this.convertValues(source["summary"], engine.IncidentSummary);
	        this.confidenceLabel = source["confidenceLabel"];
	        this.hypothesis = source["hypothesis"];
	        this.hypothesisReasons = source["hypothesisReasons"];
	        this.hypothesisStatus = source["hypothesisStatus"];
	        this.hypothesisAlternatives = this.convertValues(source["hypothesisAlternatives"], model.Hypothesis);
	        this.confidenceTrend = source["confidenceTrend"];
	        this.causalChain = source["causalChain"];
	        this.nextChecks = source["nextChecks"];
	        this.correlation = source["correlation"];
	        this.signals = this.convertValues(source["signals"], model.Signal);
	        this.evidence = this.convertValues(source["evidence"], model.EvidenceEvent);
	        this.logPatterns = this.convertValues(source["logPatterns"], model.LogPatterns);
	        this.watching = source["watching"];
	        this.expectedWatches = source["expectedWatches"];
	        this.watchNote = source["watchNote"];
	        this.hypothesisChanges = source["hypothesisChanges"];
	        this.dropped = source["dropped"];
	        this.updatedAt = source["updatedAt"];
	        this.state = this.convertValues(source["state"], model.InvestigationState);
	        this.graph = this.convertValues(source["graph"], render.GraphLayout);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace details {
	
	export class Field {
	    key: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new Field(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	    }
	}
	export class KeyValue {
	    key: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new KeyValue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	    }
	}
	export class Table {
	    columns: string[];
	    rows: string[][];
	    sensitive?: boolean;
	    valueColumn?: number;
	    rowTags?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Table(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = source["columns"];
	        this.rows = source["rows"];
	        this.sensitive = source["sensitive"];
	        this.valueColumn = source["valueColumn"];
	        this.rowTags = source["rowTags"];
	    }
	}
	export class Section {
	    id: string;
	    title: string;
	    group?: string;
	    fields?: Field[];
	    table?: Table;
	    keyValues?: KeyValue[];
	    notes?: string[];
	    code?: string;
	    altCode?: string;
	    altToggleLabel?: string;
	    history?: model.EventHistoryCoverage;
	
	    static createFrom(source: any = {}) {
	        return new Section(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.group = source["group"];
	        this.fields = this.convertValues(source["fields"], Field);
	        this.table = this.convertValues(source["table"], Table);
	        this.keyValues = this.convertValues(source["keyValues"], KeyValue);
	        this.notes = source["notes"];
	        this.code = source["code"];
	        this.altCode = source["altCode"];
	        this.altToggleLabel = source["altToggleLabel"];
	        this.history = this.convertValues(source["history"], model.EventHistoryCoverage);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StatusBadge {
	    tone: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new StatusBadge(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tone = source["tone"];
	        this.label = source["label"];
	    }
	}
	export class ObjectDetail {
	    ref: model.ObjectRef;
	    kind: string;
	    title: string;
	    category?: string;
	    status: StatusBadge;
	    summary?: Field[];
	    sections: Section[];
	
	    static createFrom(source: any = {}) {
	        return new ObjectDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = this.convertValues(source["ref"], model.ObjectRef);
	        this.kind = source["kind"];
	        this.title = source["title"];
	        this.category = source["category"];
	        this.status = this.convertValues(source["status"], StatusBadge);
	        this.summary = this.convertValues(source["summary"], Field);
	        this.sections = this.convertValues(source["sections"], Section);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

export namespace engine {
	
	export class RuleCheck {
	    object: model.ObjectRef;
	    matched: boolean;
	    facts?: string[];
	    factErrors?: string[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new RuleCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.object = this.convertValues(source["object"], model.ObjectRef);
	        this.matched = source["matched"];
	        this.facts = source["facts"];
	        this.factErrors = source["factErrors"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DryRun {
	    rule: string;
	    resource: string;
	    checks: RuleCheck[];
	    warnings?: string[];
	
	    static createFrom(source: any = {}) {
	        return new DryRun(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rule = source["rule"];
	        this.resource = source["resource"];
	        this.checks = this.convertValues(source["checks"], RuleCheck);
	        this.warnings = source["warnings"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ExtensionEntry {
	    kind: string;
	    name: string;
	    folder: string;
	    file: string;
	    document: number;
	    status: string;
	    reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExtensionEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.folder = source["folder"];
	        this.file = source["file"];
	        this.document = source["document"];
	        this.status = source["status"];
	        this.reason = source["reason"];
	    }
	}
	export class IncidentSummary {
	    context: string;
	    namespace: string;
	    query: string;
	    status: string;
	    leadingSignal: string;
	    likelyTrigger: string;
	    confidence: number;
	    readyPods: number;
	    unreadyPods: number;
	    affectedPods: number;
	    restarts: number;
	    endpointsReady: number;
	    endpointsTotal: number;
	    window: number;
	    live: boolean;
	
	    static createFrom(source: any = {}) {
	        return new IncidentSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = source["context"];
	        this.namespace = source["namespace"];
	        this.query = source["query"];
	        this.status = source["status"];
	        this.leadingSignal = source["leadingSignal"];
	        this.likelyTrigger = source["likelyTrigger"];
	        this.confidence = source["confidence"];
	        this.readyPods = source["readyPods"];
	        this.unreadyPods = source["unreadyPods"];
	        this.affectedPods = source["affectedPods"];
	        this.restarts = source["restarts"];
	        this.endpointsReady = source["endpointsReady"];
	        this.endpointsTotal = source["endpointsTotal"];
	        this.window = source["window"];
	        this.live = source["live"];
	    }
	}

}

export namespace history {
	
	export class ContextStatus {
	    context: string;
	    clusterKey?: string;
	    state: string;
	    reason?: string;
	    scope?: string;
	    highVolume?: boolean;
	    active?: boolean;
	    favorite?: boolean;
	    since?: string;
	    gaps?: model.TimeRange[];
	
	    static createFrom(source: any = {}) {
	        return new ContextStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = source["context"];
	        this.clusterKey = source["clusterKey"];
	        this.state = source["state"];
	        this.reason = source["reason"];
	        this.scope = source["scope"];
	        this.highVolume = source["highVolume"];
	        this.active = source["active"];
	        this.favorite = source["favorite"];
	        this.since = source["since"];
	        this.gaps = this.convertValues(source["gaps"], model.TimeRange);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace investigation {
	
	export class Relationship {
	    from: Ref;
	    to: Ref;
	    kind: string;
	
	    static createFrom(source: any = {}) {
	        return new Relationship(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = this.convertValues(source["from"], Ref);
	        this.to = this.convertValues(source["to"], Ref);
	        this.kind = source["kind"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RelatedCRD {
	    extension: string;
	    group: string;
	    kind: string;
	    refs: Ref[];
	
	    static createFrom(source: any = {}) {
	        return new RelatedCRD(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.extension = source["extension"];
	        this.group = source["group"];
	        this.kind = source["kind"];
	        this.refs = this.convertValues(source["refs"], Ref);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Ref {
	    kind: string;
	    name: string;
	    namespace?: string;
	    apiVersion?: string;
	
	    static createFrom(source: any = {}) {
	        return new Ref(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.apiVersion = source["apiVersion"];
	    }
	}
	export class InvestigationScope {
	    rootKind: string;
	    rootName: string;
	    namespace: string;
	    deployments?: Ref[];
	    statefulSets?: Ref[];
	    daemonSets?: Ref[];
	    replicaSets?: Ref[];
	    pods?: Ref[];
	    jobs?: Ref[];
	    cronJobs?: Ref[];
	    services?: Ref[];
	    ingresses?: Ref[];
	    endpoints?: Ref[];
	    endpointSlices?: Ref[];
	    nodes?: Ref[];
	    events?: Ref[];
	    configMaps?: Ref[];
	    secrets?: Ref[];
	    pvcs?: Ref[];
	    hpas?: Ref[];
	    serviceAccounts?: Ref[];
	    roles?: Ref[];
	    roleBindings?: Ref[];
	    pdbs?: Ref[];
	    networkPolicies?: Ref[];
	    relatedCRDs?: RelatedCRD[];
	    extensions?: string[];
	    relationships?: Relationship[];
	
	    static createFrom(source: any = {}) {
	        return new InvestigationScope(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rootKind = source["rootKind"];
	        this.rootName = source["rootName"];
	        this.namespace = source["namespace"];
	        this.deployments = this.convertValues(source["deployments"], Ref);
	        this.statefulSets = this.convertValues(source["statefulSets"], Ref);
	        this.daemonSets = this.convertValues(source["daemonSets"], Ref);
	        this.replicaSets = this.convertValues(source["replicaSets"], Ref);
	        this.pods = this.convertValues(source["pods"], Ref);
	        this.jobs = this.convertValues(source["jobs"], Ref);
	        this.cronJobs = this.convertValues(source["cronJobs"], Ref);
	        this.services = this.convertValues(source["services"], Ref);
	        this.ingresses = this.convertValues(source["ingresses"], Ref);
	        this.endpoints = this.convertValues(source["endpoints"], Ref);
	        this.endpointSlices = this.convertValues(source["endpointSlices"], Ref);
	        this.nodes = this.convertValues(source["nodes"], Ref);
	        this.events = this.convertValues(source["events"], Ref);
	        this.configMaps = this.convertValues(source["configMaps"], Ref);
	        this.secrets = this.convertValues(source["secrets"], Ref);
	        this.pvcs = this.convertValues(source["pvcs"], Ref);
	        this.hpas = this.convertValues(source["hpas"], Ref);
	        this.serviceAccounts = this.convertValues(source["serviceAccounts"], Ref);
	        this.roles = this.convertValues(source["roles"], Ref);
	        this.roleBindings = this.convertValues(source["roleBindings"], Ref);
	        this.pdbs = this.convertValues(source["pdbs"], Ref);
	        this.networkPolicies = this.convertValues(source["networkPolicies"], Ref);
	        this.relatedCRDs = this.convertValues(source["relatedCRDs"], RelatedCRD);
	        this.extensions = source["extensions"];
	        this.relationships = this.convertValues(source["relationships"], Relationship);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

export namespace kube {
	
	export class BrowseMetricsResult {
	    available: boolean;
	    note?: string;
	    summary: model.MetricsSummary;
	
	    static createFrom(source: any = {}) {
	        return new BrowseMetricsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.note = source["note"];
	        this.summary = this.convertValues(source["summary"], model.MetricsSummary);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ClusterNodeItem {
	    name: string;
	    ready: boolean;
	    memoryPressure: boolean;
	    diskPressure: boolean;
	    pidPressure: boolean;
	    unschedulable: boolean;
	    kubeletVersion?: string;
	    role?: string;
	
	    static createFrom(source: any = {}) {
	        return new ClusterNodeItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ready = source["ready"];
	        this.memoryPressure = source["memoryPressure"];
	        this.diskPressure = source["diskPressure"];
	        this.pidPressure = source["pidPressure"];
	        this.unschedulable = source["unschedulable"];
	        this.kubeletVersion = source["kubeletVersion"];
	        this.role = source["role"];
	    }
	}
	export class ClusterNodeSummary {
	    total: number;
	    ready: number;
	    notReady: number;
	    pressured: number;
	
	    static createFrom(source: any = {}) {
	        return new ClusterNodeSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.ready = source["ready"];
	        this.notReady = source["notReady"];
	        this.pressured = source["pressured"];
	    }
	}
	export class ContextOption {
	    name: string;
	    cluster: string;
	    user: string;
	    namespace: string;
	    version?: string;
	    isCurrent: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ContextOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.cluster = source["cluster"];
	        this.user = source["user"];
	        this.namespace = source["namespace"];
	        this.version = source["version"];
	        this.isCurrent = source["isCurrent"];
	    }
	}
	export class ClusterState {
	    kubeconfigPath: string;
	    currentContext: string;
	    selectedContext: string;
	    selectedNamespace: string;
	    cluster: string;
	    user: string;
	    contexts: ContextOption[];
	    namespaces: string[];
	    syncedAt: string;
	    syncError?: string;
	    syncWarning?: string;
	
	    static createFrom(source: any = {}) {
	        return new ClusterState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kubeconfigPath = source["kubeconfigPath"];
	        this.currentContext = source["currentContext"];
	        this.selectedContext = source["selectedContext"];
	        this.selectedNamespace = source["selectedNamespace"];
	        this.cluster = source["cluster"];
	        this.user = source["user"];
	        this.contexts = this.convertValues(source["contexts"], ContextOption);
	        this.namespaces = source["namespaces"];
	        this.syncedAt = source["syncedAt"];
	        this.syncError = source["syncError"];
	        this.syncWarning = source["syncWarning"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ClusterVersionGroup {
	    count: number;
	    label?: string;
	    skewed: boolean;
	    versions?: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new ClusterVersionGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.label = source["label"];
	        this.skewed = source["skewed"];
	        this.versions = source["versions"];
	    }
	}
	export class ClusterVersionSummary {
	    apiServer?: string;
	    controlPlane: ClusterVersionGroup;
	    workers: ClusterVersionGroup;
	    skewed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ClusterVersionSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.apiServer = source["apiServer"];
	        this.controlPlane = this.convertValues(source["controlPlane"], ClusterVersionGroup);
	        this.workers = this.convertValues(source["workers"], ClusterVersionGroup);
	        this.skewed = source["skewed"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ClusterStatus {
	    available: boolean;
	    collectedAt: string;
	    kubernetesVersion?: string;
	    platform?: string;
	    apiReachable: boolean;
	    error?: string;
	    nodes: ClusterNodeSummary;
	    nodeItems?: ClusterNodeItem[];
	    versions: ClusterVersionSummary;
	    namespaceCount?: number;
	
	    static createFrom(source: any = {}) {
	        return new ClusterStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.collectedAt = source["collectedAt"];
	        this.kubernetesVersion = source["kubernetesVersion"];
	        this.platform = source["platform"];
	        this.apiReachable = source["apiReachable"];
	        this.error = source["error"];
	        this.nodes = this.convertValues(source["nodes"], ClusterNodeSummary);
	        this.nodeItems = this.convertValues(source["nodeItems"], ClusterNodeItem);
	        this.versions = this.convertValues(source["versions"], ClusterVersionSummary);
	        this.namespaceCount = source["namespaceCount"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class DebugAccess {
	    ephemeral: string;
	    copy: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugAccess(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ephemeral = source["ephemeral"];
	        this.copy = source["copy"];
	        this.error = source["error"];
	    }
	}
	export class DebugContainer {
	    namespace: string;
	    pod: string;
	    podUid?: string;
	    name: string;
	    image: string;
	    target?: string;
	    state: string;
	    startedAt?: string;
	    finishedAt?: string;
	    exitCode?: number;
	    reason?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugContainer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.pod = source["pod"];
	        this.podUid = source["podUid"];
	        this.name = source["name"];
	        this.image = source["image"];
	        this.target = source["target"];
	        this.state = source["state"];
	        this.startedAt = source["startedAt"];
	        this.finishedAt = source["finishedAt"];
	        this.exitCode = source["exitCode"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	    }
	}
	export class DebugContainerList {
	    items: DebugContainer[];
	    total: number;
	    podsScanned: number;
	    truncated?: boolean;
	    allNamespaces: boolean;
	    deniedNamespaces?: string[];
	    accessState: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugContainerList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], DebugContainer);
	        this.total = source["total"];
	        this.podsScanned = source["podsScanned"];
	        this.truncated = source["truncated"];
	        this.allNamespaces = source["allNamespaces"];
	        this.deniedNamespaces = source["deniedNamespaces"];
	        this.accessState = source["accessState"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class KubectlInfo {
	    activePath: string;
	    bundledPath: string;
	    systemPath: string;
	    clusterMatchedPath?: string;
	    source: string;
	    version?: string;
	    clusterVersion?: string;
	    matchClusterKubectl: boolean;
	    clusterSkewDetected: boolean;
	    available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new KubectlInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.activePath = source["activePath"];
	        this.bundledPath = source["bundledPath"];
	        this.systemPath = source["systemPath"];
	        this.clusterMatchedPath = source["clusterMatchedPath"];
	        this.source = source["source"];
	        this.version = source["version"];
	        this.clusterVersion = source["clusterVersion"];
	        this.matchClusterKubectl = source["matchClusterKubectl"];
	        this.clusterSkewDetected = source["clusterSkewDetected"];
	        this.available = source["available"];
	    }
	}
	export class NetworkProxyOptions {
	    httpProxy: string;
	    httpsProxy: string;
	    noProxy: string;
	
	    static createFrom(source: any = {}) {
	        return new NetworkProxyOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.httpProxy = source["httpProxy"];
	        this.httpsProxy = source["httpsProxy"];
	        this.noProxy = source["noProxy"];
	    }
	}
	export class RecentWarnings {
	    events: model.EventRecord[];
	    total: number;
	    accessState: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentWarnings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.events = this.convertValues(source["events"], model.EventRecord);
	        this.total = source["total"];
	        this.accessState = source["accessState"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ResourceManifest {
	    command: string;
	    yaml: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ResourceManifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.yaml = source["yaml"];
	        this.error = source["error"];
	    }
	}

}

export namespace logstream {
	
	export class Line {
	    seq: number;
	    timestamp: string;
	    namespace: string;
	    pod: string;
	    container: string;
	    severity: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Line(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.seq = source["seq"];
	        this.timestamp = source["timestamp"];
	        this.namespace = source["namespace"];
	        this.pod = source["pod"];
	        this.container = source["container"];
	        this.severity = source["severity"];
	        this.text = source["text"];
	    }
	}
	export class Source {
	    namespace: string;
	    label: string;
	    follows: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Source(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.label = source["label"];
	        this.follows = source["follows"];
	    }
	}
	export class Target {
	    namespace: string;
	    pods?: string[];
	    kind?: string;
	    name?: string;
	    labelSelector?: string;
	
	    static createFrom(source: any = {}) {
	        return new Target(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.pods = source["pods"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.labelSelector = source["labelSelector"];
	    }
	}
	export class Spec {
	    targets: Target[];
	    container?: string;
	    tailLines?: number;
	    sinceSeconds?: number;
	
	    static createFrom(source: any = {}) {
	        return new Spec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.targets = this.convertValues(source["targets"], Target);
	        this.container = source["container"];
	        this.tailLines = source["tailLines"];
	        this.sinceSeconds = source["sinceSeconds"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Status {
	    id?: string;
	    active: boolean;
	    paused: boolean;
	    spec: Spec;
	    sources?: Source[];
	    dropped: number;
	    notices?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.active = source["active"];
	        this.paused = source["paused"];
	        this.spec = this.convertValues(source["spec"], Spec);
	        this.sources = this.convertValues(source["sources"], Source);
	        this.dropped = source["dropped"];
	        this.notices = source["notices"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {
	
	export class CatalogOptions {
	    namespace: string;
	    allNamespaces: boolean;
	    namespaces: string[];
	    kubeconfig: string;
	    context: string;
	    includeCounts: boolean;
	    countResourceIds: string[];
	    refresh: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CatalogOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.allNamespaces = source["allNamespaces"];
	        this.namespaces = source["namespaces"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	        this.includeCounts = source["includeCounts"];
	        this.countResourceIds = source["countResourceIds"];
	        this.refresh = source["refresh"];
	    }
	}
	export class DebugAccessOptions {
	    namespace: string;
	    kubeconfig: string;
	    context: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugAccessOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	    }
	}
	export class DebugContainersOptions {
	    namespace: string;
	    allNamespaces: boolean;
	    namespaces: string[];
	    kubeconfig: string;
	    context: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugContainersOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.allNamespaces = source["allNamespaces"];
	        this.namespaces = source["namespaces"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	    }
	}
	export class DiscoverOptions {
	    query: string;
	    namespace: string;
	    allNamespaces: boolean;
	    namespaces: string[];
	    kubeconfig: string;
	    context: string;
	
	    static createFrom(source: any = {}) {
	        return new DiscoverOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.namespace = source["namespace"];
	        this.allNamespaces = source["allNamespaces"];
	        this.namespaces = source["namespaces"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	    }
	}
	export class EventHistorySettings {
	    available: boolean;
	    enabled: boolean;
	    retentionDays: number;
	    maxMB: number;
	    eventTTLMinutes: number;
	    sizeBytes: number;
	    path?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new EventHistorySettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.enabled = source["enabled"];
	        this.retentionDays = source["retentionDays"];
	        this.maxMB = source["maxMB"];
	        this.eventTTLMinutes = source["eventTTLMinutes"];
	        this.sizeBytes = source["sizeBytes"];
	        this.path = source["path"];
	        this.error = source["error"];
	    }
	}
	export class ExtensionTestResult {
	    namespace: string;
	    context: string;
	    runs: engine.DryRun[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new ExtensionTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.context = source["context"];
	        this.runs = this.convertValues(source["runs"], engine.DryRun);
	        this.warnings = source["warnings"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LinkedFolder {
	    path: string;
	    found: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LinkedFolder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.found = source["found"];
	    }
	}
	export class ExtensionsView {
	    ownFolder: string;
	    linked: LinkedFolder[];
	    entries: engine.ExtensionEntry[];
	    problems: string[];
	    collectors: number;
	    rules: number;
	
	    static createFrom(source: any = {}) {
	        return new ExtensionsView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ownFolder = source["ownFolder"];
	        this.linked = this.convertValues(source["linked"], LinkedFolder);
	        this.entries = this.convertValues(source["entries"], engine.ExtensionEntry);
	        this.problems = source["problems"];
	        this.collectors = source["collectors"];
	        this.rules = source["rules"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetBrowseMetricsOptions {
	    namespace: string;
	    allNamespaces: boolean;
	    namespaces: string[];
	    kubeconfig: string;
	    context: string;
	
	    static createFrom(source: any = {}) {
	        return new GetBrowseMetricsOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.allNamespaces = source["allNamespaces"];
	        this.namespaces = source["namespaces"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	    }
	}
	
	export class ListCatalogEntitiesOptions {
	    resourceId: string;
	    namespace: string;
	    allNamespaces: boolean;
	    namespaces: string[];
	    clusterScoped: boolean;
	    kubeconfig: string;
	    context: string;
	
	    static createFrom(source: any = {}) {
	        return new ListCatalogEntitiesOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.resourceId = source["resourceId"];
	        this.namespace = source["namespace"];
	        this.allNamespaces = source["allNamespaces"];
	        this.namespaces = source["namespaces"];
	        this.clusterScoped = source["clusterScoped"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	    }
	}
	export class LogStreamOptions {
	    streamId?: string;
	    targets: logstream.Target[];
	    container: string;
	    tailLines: number;
	    sinceSeconds: number;
	    maxLogRequests: number;
	    mergeIntoActive: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LogStreamOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.streamId = source["streamId"];
	        this.targets = this.convertValues(source["targets"], logstream.Target);
	        this.container = source["container"];
	        this.tailLines = source["tailLines"];
	        this.sinceSeconds = source["sinceSeconds"];
	        this.maxLogRequests = source["maxLogRequests"];
	        this.mergeIntoActive = source["mergeIntoActive"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MCPSetupInfo {
	    executable: string;
	    translocated: boolean;
	    version: string;
	    historyDir: string;
	    standalonePath: string;
	
	    static createFrom(source: any = {}) {
	        return new MCPSetupInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.executable = source["executable"];
	        this.translocated = source["translocated"];
	        this.version = source["version"];
	        this.historyDir = source["historyDir"];
	        this.standalonePath = source["standalonePath"];
	    }
	}
	export class OpenWindowOptions {
	    context: string;
	    namespace: string;
	    kubeconfig: string;
	
	    static createFrom(source: any = {}) {
	        return new OpenWindowOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = source["context"];
	        this.namespace = source["namespace"];
	        this.kubeconfig = source["kubeconfig"];
	    }
	}
	export class ReachChoicesOptions {
	    context: string;
	    kubeconfig: string;
	    namespace: string;
	
	    static createFrom(source: any = {}) {
	        return new ReachChoicesOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = source["context"];
	        this.kubeconfig = source["kubeconfig"];
	        this.namespace = source["namespace"];
	    }
	}
	export class ReachOptions {
	    context: string;
	    kubeconfig: string;
	    namespace: string;
	    from: string;
	    toNamespace: string;
	    to: string;
	    port: string;
	    protocol: string;
	
	    static createFrom(source: any = {}) {
	        return new ReachOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = source["context"];
	        this.kubeconfig = source["kubeconfig"];
	        this.namespace = source["namespace"];
	        this.from = source["from"];
	        this.toNamespace = source["toNamespace"];
	        this.to = source["to"];
	        this.port = source["port"];
	        this.protocol = source["protocol"];
	    }
	}
	export class RecentWarningsOptions {
	    namespace: string;
	    allNamespaces: boolean;
	    namespaces: string[];
	    kubeconfig: string;
	    context: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentWarningsOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.allNamespaces = source["allNamespaces"];
	        this.namespaces = source["namespaces"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	    }
	}
	export class ResourceManifestOptions {
	    resourceId: string;
	    kind: string;
	    name: string;
	    namespace: string;
	    clusterScoped: boolean;
	    kubeconfig: string;
	    context: string;
	
	    static createFrom(source: any = {}) {
	        return new ResourceManifestOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.resourceId = source["resourceId"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.clusterScoped = source["clusterScoped"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	    }
	}
	export class StartCatalogEntityWatchOptions {
	    resourceId: string;
	    namespace: string;
	    allNamespaces: boolean;
	    namespaces: string[];
	    clusterScoped: boolean;
	    kubeconfig: string;
	    context: string;
	    watchKey: string;
	
	    static createFrom(source: any = {}) {
	        return new StartCatalogEntityWatchOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.resourceId = source["resourceId"];
	        this.namespace = source["namespace"];
	        this.allNamespaces = source["allNamespaces"];
	        this.namespaces = source["namespaces"];
	        this.clusterScoped = source["clusterScoped"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	        this.watchKey = source["watchKey"];
	    }
	}
	export class StartOptions {
	    query: string;
	    namespace: string;
	    kubeconfig: string;
	    context: string;
	    tail: number;
	    refreshSec: number;
	    windowSec: number;
	    autoRefresh?: boolean;
	    useMetricsServer?: boolean;
	    checkAdmissionPerimeter?: boolean;
	    noLogs: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StartOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.namespace = source["namespace"];
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	        this.tail = source["tail"];
	        this.refreshSec = source["refreshSec"];
	        this.windowSec = source["windowSec"];
	        this.autoRefresh = source["autoRefresh"];
	        this.useMetricsServer = source["useMetricsServer"];
	        this.checkAdmissionPerimeter = source["checkAdmissionPerimeter"];
	        this.noLogs = source["noLogs"];
	    }
	}
	export class TerminalInfo {
	    id: string;
	    shell: string;
	    context: string;
	    namespace: string;
	    notice?: string;
	
	    static createFrom(source: any = {}) {
	        return new TerminalInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.shell = source["shell"];
	        this.context = source["context"];
	        this.namespace = source["namespace"];
	        this.notice = source["notice"];
	    }
	}
	export class TerminalOptions {
	    kubeconfig: string;
	    context: string;
	    namespace: string;
	    shell: string;
	    cols: number;
	    rows: number;
	
	    static createFrom(source: any = {}) {
	        return new TerminalOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kubeconfig = source["kubeconfig"];
	        this.context = source["context"];
	        this.namespace = source["namespace"];
	        this.shell = source["shell"];
	        this.cols = source["cols"];
	        this.rows = source["rows"];
	    }
	}
	export class TerminalShellChoice {
	    id: string;
	    label: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new TerminalShellChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.path = source["path"];
	    }
	}
	export class UpdateStatus {
	    ready: boolean;
	    version?: string;
	    message: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ready = source["ready"];
	        this.version = source["version"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}

}

export namespace model {
	
	export class ActiveWatch {
	    name: string;
	    resource: string;
	    namespace?: string;
	    startedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ActiveWatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.resource = source["resource"];
	        this.namespace = source["namespace"];
	        this.startedAt = source["startedAt"];
	    }
	}
	export class AdmissionWebhookSignal {
	    timestamp: string;
	    reason?: string;
	    message: string;
	    outcome?: string;
	
	    static createFrom(source: any = {}) {
	        return new AdmissionWebhookSignal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	        this.outcome = source["outcome"];
	    }
	}
	export class AdmissionWebhookCandidate {
	    configKind: string;
	    configName: string;
	    webhookName: string;
	    namespaceScopeLabel: string;
	    failurePolicy?: string;
	    timeoutSeconds?: number;
	    serviceRef?: string;
	    matchSummary?: string;
	    recentSignals?: AdmissionWebhookSignal[];
	
	    static createFrom(source: any = {}) {
	        return new AdmissionWebhookCandidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configKind = source["configKind"];
	        this.configName = source["configName"];
	        this.webhookName = source["webhookName"];
	        this.namespaceScopeLabel = source["namespaceScopeLabel"];
	        this.failurePolicy = source["failurePolicy"];
	        this.timeoutSeconds = source["timeoutSeconds"];
	        this.serviceRef = source["serviceRef"];
	        this.matchSummary = source["matchSummary"];
	        this.recentSignals = this.convertValues(source["recentSignals"], AdmissionWebhookSignal);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdmissionPerimeterSummary {
	    checkedAt: string;
	    status: string;
	    permissionNote?: string;
	    missingWorkload: boolean;
	    candidates?: AdmissionWebhookCandidate[];
	
	    static createFrom(source: any = {}) {
	        return new AdmissionPerimeterSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.checkedAt = source["checkedAt"];
	        this.status = source["status"];
	        this.permissionNote = source["permissionNote"];
	        this.missingWorkload = source["missingWorkload"];
	        this.candidates = this.convertValues(source["candidates"], AdmissionWebhookCandidate);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class CatalogAffinityRuleRow {
	    type: string;
	    weight?: string;
	    topology?: string;
	    namespaces?: string;
	    match?: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogAffinityRuleRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.weight = source["weight"];
	        this.topology = source["topology"];
	        this.namespaces = source["namespaces"];
	        this.match = source["match"];
	    }
	}
	export class CatalogCondition {
	    type: string;
	    status: string;
	    reason?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogCondition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.status = source["status"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	    }
	}
	export class CatalogContainerStatus {
	    name: string;
	    state: string;
	    ready: boolean;
	    init?: boolean;
	    reason?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogContainerStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.state = source["state"];
	        this.ready = source["ready"];
	        this.init = source["init"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	    }
	}
	export class CatalogDataEntry {
	    key: string;
	    value?: string;
	    sizeBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogDataEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	        this.sizeBytes = source["sizeBytes"];
	    }
	}
	export class CatalogTaintRow {
	    key: string;
	    value?: string;
	    effect?: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogTaintRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	        this.effect = source["effect"];
	    }
	}
	export class CatalogTolerationRow {
	    key: string;
	    operator?: string;
	    value?: string;
	    effect?: string;
	    seconds?: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogTolerationRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.operator = source["operator"];
	        this.value = source["value"];
	        this.effect = source["effect"];
	        this.seconds = source["seconds"];
	    }
	}
	export class CatalogKVPair {
	    key: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogKVPair(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	    }
	}
	export class CatalogScheduling {
	    nodeSelector?: CatalogKVPair[];
	    tolerations?: CatalogTolerationRow[];
	    affinity?: CatalogAffinityRuleRow[];
	    taints?: CatalogTaintRow[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogScheduling(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodeSelector = this.convertValues(source["nodeSelector"], CatalogKVPair);
	        this.tolerations = this.convertValues(source["tolerations"], CatalogTolerationRow);
	        this.affinity = this.convertValues(source["affinity"], CatalogAffinityRuleRow);
	        this.taints = this.convertValues(source["taints"], CatalogTaintRow);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NodeCatalogResources {
	    roles?: string;
	    kubeletVersion?: string;
	    taintCount?: number;
	    taintsSummary?: string;
	    capacityCpuMilli?: number;
	    allocatableCpuMilli?: number;
	    capacityMemoryBytes?: number;
	    allocatableMemoryBytes?: number;
	    capacityDiskBytes?: number;
	    allocatableDiskBytes?: number;
	    ready?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NodeCatalogResources(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.roles = source["roles"];
	        this.kubeletVersion = source["kubeletVersion"];
	        this.taintCount = source["taintCount"];
	        this.taintsSummary = source["taintsSummary"];
	        this.capacityCpuMilli = source["capacityCpuMilli"];
	        this.allocatableCpuMilli = source["allocatableCpuMilli"];
	        this.capacityMemoryBytes = source["capacityMemoryBytes"];
	        this.allocatableMemoryBytes = source["allocatableMemoryBytes"];
	        this.capacityDiskBytes = source["capacityDiskBytes"];
	        this.allocatableDiskBytes = source["allocatableDiskBytes"];
	        this.ready = source["ready"];
	    }
	}
	export class CatalogEntity {
	    resourceId: string;
	    name: string;
	    namespace?: string;
	    uid?: string;
	    resourceVersion?: string;
	    generation?: number;
	    kind: string;
	    apiVersion: string;
	    creationTimestamp?: string;
	    statusHint?: string;
	    nodeName?: string;
	    containerNames?: string[];
	    restartCount?: number;
	    ownerKind?: string;
	    ownerName?: string;
	    qosClass?: string;
	    containers?: CatalogContainerStatus[];
	    desiredReplicas?: number;
	    currentReplicas?: number;
	    readyReplicas?: number;
	    availableReplicas?: number;
	    updatedReplicas?: number;
	    unavailableReplicas?: number;
	    misscheduled?: number;
	    succeeded?: number;
	    completions?: number;
	    jobDuration?: string;
	    schedule?: string;
	    suspend?: boolean;
	    activeJobs?: number;
	    lastScheduleTime?: string;
	    conditions?: CatalogCondition[];
	    serviceType?: string;
	    clusterIP?: string;
	    externalIPs?: string[];
	    ports?: string[];
	    selector?: string;
	    readyEndpoints?: number;
	    totalEndpoints?: number;
	    endpointSummary?: string;
	    serviceName?: string;
	    addressType?: string;
	    loadBalancers?: string[];
	    ingressRulesSummary?: string;
	    ingressController?: string;
	    parameterAPIGroup?: string;
	    parameterScope?: string;
	    parameterKind?: string;
	    parameterNamespace?: string;
	    policyTypes?: string[];
	    provisioner?: string;
	    reclaimPolicy?: string;
	    volumeBindingMode?: string;
	    isDefault?: boolean;
	    volumeName?: string;
	    storageClassName?: string;
	    capacity?: string;
	    accessModes?: string[];
	    claimRef?: string;
	    dataKeys?: number;
	    secretType?: string;
	    scaleTarget?: string;
	    metricsSummary?: string;
	    minReplicas?: number;
	    maxReplicas?: number;
	    pdbMinAvailable?: string;
	    pdbMaxUnavailable?: string;
	    pdbDisruptionsAllowed?: number;
	    configMapData?: CatalogDataEntry[];
	    leaseHolder?: string;
	    nodeResources?: NodeCatalogResources;
	    scheduling?: CatalogScheduling;
	    cpuUsageMilli?: number;
	    memUsageMi?: number;
	    cpuRequestMilli?: number;
	    cpuLimitMilli?: number;
	    memRequestMi?: number;
	    memLimitMi?: number;
	    tableFields?: Record<string, string>;
	    helmStorageKind?: string;
	    helmStorageName?: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogEntity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.resourceId = source["resourceId"];
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.uid = source["uid"];
	        this.resourceVersion = source["resourceVersion"];
	        this.generation = source["generation"];
	        this.kind = source["kind"];
	        this.apiVersion = source["apiVersion"];
	        this.creationTimestamp = source["creationTimestamp"];
	        this.statusHint = source["statusHint"];
	        this.nodeName = source["nodeName"];
	        this.containerNames = source["containerNames"];
	        this.restartCount = source["restartCount"];
	        this.ownerKind = source["ownerKind"];
	        this.ownerName = source["ownerName"];
	        this.qosClass = source["qosClass"];
	        this.containers = this.convertValues(source["containers"], CatalogContainerStatus);
	        this.desiredReplicas = source["desiredReplicas"];
	        this.currentReplicas = source["currentReplicas"];
	        this.readyReplicas = source["readyReplicas"];
	        this.availableReplicas = source["availableReplicas"];
	        this.updatedReplicas = source["updatedReplicas"];
	        this.unavailableReplicas = source["unavailableReplicas"];
	        this.misscheduled = source["misscheduled"];
	        this.succeeded = source["succeeded"];
	        this.completions = source["completions"];
	        this.jobDuration = source["jobDuration"];
	        this.schedule = source["schedule"];
	        this.suspend = source["suspend"];
	        this.activeJobs = source["activeJobs"];
	        this.lastScheduleTime = source["lastScheduleTime"];
	        this.conditions = this.convertValues(source["conditions"], CatalogCondition);
	        this.serviceType = source["serviceType"];
	        this.clusterIP = source["clusterIP"];
	        this.externalIPs = source["externalIPs"];
	        this.ports = source["ports"];
	        this.selector = source["selector"];
	        this.readyEndpoints = source["readyEndpoints"];
	        this.totalEndpoints = source["totalEndpoints"];
	        this.endpointSummary = source["endpointSummary"];
	        this.serviceName = source["serviceName"];
	        this.addressType = source["addressType"];
	        this.loadBalancers = source["loadBalancers"];
	        this.ingressRulesSummary = source["ingressRulesSummary"];
	        this.ingressController = source["ingressController"];
	        this.parameterAPIGroup = source["parameterAPIGroup"];
	        this.parameterScope = source["parameterScope"];
	        this.parameterKind = source["parameterKind"];
	        this.parameterNamespace = source["parameterNamespace"];
	        this.policyTypes = source["policyTypes"];
	        this.provisioner = source["provisioner"];
	        this.reclaimPolicy = source["reclaimPolicy"];
	        this.volumeBindingMode = source["volumeBindingMode"];
	        this.isDefault = source["isDefault"];
	        this.volumeName = source["volumeName"];
	        this.storageClassName = source["storageClassName"];
	        this.capacity = source["capacity"];
	        this.accessModes = source["accessModes"];
	        this.claimRef = source["claimRef"];
	        this.dataKeys = source["dataKeys"];
	        this.secretType = source["secretType"];
	        this.scaleTarget = source["scaleTarget"];
	        this.metricsSummary = source["metricsSummary"];
	        this.minReplicas = source["minReplicas"];
	        this.maxReplicas = source["maxReplicas"];
	        this.pdbMinAvailable = source["pdbMinAvailable"];
	        this.pdbMaxUnavailable = source["pdbMaxUnavailable"];
	        this.pdbDisruptionsAllowed = source["pdbDisruptionsAllowed"];
	        this.configMapData = this.convertValues(source["configMapData"], CatalogDataEntry);
	        this.leaseHolder = source["leaseHolder"];
	        this.nodeResources = this.convertValues(source["nodeResources"], NodeCatalogResources);
	        this.scheduling = this.convertValues(source["scheduling"], CatalogScheduling);
	        this.cpuUsageMilli = source["cpuUsageMilli"];
	        this.memUsageMi = source["memUsageMi"];
	        this.cpuRequestMilli = source["cpuRequestMilli"];
	        this.cpuLimitMilli = source["cpuLimitMilli"];
	        this.memRequestMi = source["memRequestMi"];
	        this.memLimitMi = source["memLimitMi"];
	        this.tableFields = source["tableFields"];
	        this.helmStorageKind = source["helmStorageKind"];
	        this.helmStorageName = source["helmStorageName"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogEntityList {
	    entities: CatalogEntity[];
	    accessState: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogEntityList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entities = this.convertValues(source["entities"], CatalogEntity);
	        this.accessState = source["accessState"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	export class CollectorStatus {
	    collector: string;
	    status: string;
	    detail?: string;
	
	    static createFrom(source: any = {}) {
	        return new CollectorStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.collector = source["collector"];
	        this.status = source["status"];
	        this.detail = source["detail"];
	    }
	}
	export class ContainerStatus {
	    podName: string;
	    name: string;
	    init?: boolean;
	    image: string;
	    ready: boolean;
	    restartCount: number;
	    state: string;
	    reason?: string;
	    message?: string;
	    exitCode?: number;
	    startedAt?: string;
	    finishedAt?: string;
	    lastState?: string;
	    lastReason?: string;
	    lastExitCode?: number;
	    lastMessage?: string;
	    lastFinishedAt?: string;
	    requestsCPU?: string;
	    requestsMem?: string;
	    limitsCPU?: string;
	    limitsMem?: string;
	    command?: string[];
	    args?: string[];
	    ports?: string[];
	    portNames?: string[];
	    readinessProbe?: string;
	    livenessProbe?: string;
	    preStop?: string;
	    preStopSleepSeconds?: number;
	    mounts?: string[];
	    readOnlyRootFS?: boolean;
	    heapSetting?: string;
	    heapMi?: number;
	    heapPercent?: number;
	    memoryVolumes?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ContainerStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.podName = source["podName"];
	        this.name = source["name"];
	        this.init = source["init"];
	        this.image = source["image"];
	        this.ready = source["ready"];
	        this.restartCount = source["restartCount"];
	        this.state = source["state"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	        this.exitCode = source["exitCode"];
	        this.startedAt = source["startedAt"];
	        this.finishedAt = source["finishedAt"];
	        this.lastState = source["lastState"];
	        this.lastReason = source["lastReason"];
	        this.lastExitCode = source["lastExitCode"];
	        this.lastMessage = source["lastMessage"];
	        this.lastFinishedAt = source["lastFinishedAt"];
	        this.requestsCPU = source["requestsCPU"];
	        this.requestsMem = source["requestsMem"];
	        this.limitsCPU = source["limitsCPU"];
	        this.limitsMem = source["limitsMem"];
	        this.command = source["command"];
	        this.args = source["args"];
	        this.ports = source["ports"];
	        this.portNames = source["portNames"];
	        this.readinessProbe = source["readinessProbe"];
	        this.livenessProbe = source["livenessProbe"];
	        this.preStop = source["preStop"];
	        this.preStopSleepSeconds = source["preStopSleepSeconds"];
	        this.mounts = source["mounts"];
	        this.readOnlyRootFS = source["readOnlyRootFS"];
	        this.heapSetting = source["heapSetting"];
	        this.heapMi = source["heapMi"];
	        this.heapPercent = source["heapPercent"];
	        this.memoryVolumes = source["memoryVolumes"];
	    }
	}
	export class ContainerUsage {
	    Pod: string;
	    Container: string;
	    CPUUsageM: number;
	    MemUsageMi: number;
	    Window: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerUsage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Pod = source["Pod"];
	        this.Container = source["Container"];
	        this.CPUUsageM = source["CPUUsageM"];
	        this.MemUsageMi = source["MemUsageMi"];
	        this.Window = source["Window"];
	    }
	}
	export class TimeRange {
	    from: string;
	    to: string;
	    reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new TimeRange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.reason = source["reason"];
	    }
	}
	export class EventHistoryCoverage {
	    since?: string;
	    gaps?: TimeRange[];
	    recordedEvents?: number;
	    lastRecorded?: string;
	
	    static createFrom(source: any = {}) {
	        return new EventHistoryCoverage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.since = source["since"];
	        this.gaps = this.convertValues(source["gaps"], TimeRange);
	        this.recordedEvents = source["recordedEvents"];
	        this.lastRecorded = source["lastRecorded"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ObjectRef {
	    kind: string;
	    name: string;
	    namespace?: string;
	    uid?: string;
	
	    static createFrom(source: any = {}) {
	        return new ObjectRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.uid = source["uid"];
	    }
	}
	export class EventRecord {
	    timestamp: string;
	    type: string;
	    reason: string;
	    message: string;
	    count: number;
	    source?: string;
	    involvedObject: ObjectRef;
	    uid?: string;
	    firstSeen?: string;
	    lastSeen?: string;
	    recorded?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EventRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.type = source["type"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	        this.count = source["count"];
	        this.source = source["source"];
	        this.involvedObject = this.convertValues(source["involvedObject"], ObjectRef);
	        this.uid = source["uid"];
	        this.firstSeen = source["firstSeen"];
	        this.lastSeen = source["lastSeen"];
	        this.recorded = source["recorded"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LogWord {
	    rank: number;
	    word: string;
	    count: number;
	    tf: number;
	    idf: number;
	    lift: number;
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new LogWord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rank = source["rank"];
	        this.word = source["word"];
	        this.count = source["count"];
	        this.tf = source["tf"];
	        this.idf = source["idf"];
	        this.lift = source["lift"];
	        this.score = source["score"];
	    }
	}
	export class LogSample {
	    message: string;
	    pod: string;
	    container: string;
	    timestamp: string;
	    severity: string;
	
	    static createFrom(source: any = {}) {
	        return new LogSample(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.message = source["message"];
	        this.pod = source["pod"];
	        this.container = source["container"];
	        this.timestamp = source["timestamp"];
	        this.severity = source["severity"];
	    }
	}
	export class LogTemplate {
	    id: string;
	    template: string;
	    count: number;
	    pct: number;
	    trend: string;
	    trendPct: number;
	    sparkline?: number[];
	    volumeHistory?: number[];
	    severity: string;
	    pods: string[];
	    samples: LogSample[];
	    keywords?: LogWord[];
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new LogTemplate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.template = source["template"];
	        this.count = source["count"];
	        this.pct = source["pct"];
	        this.trend = source["trend"];
	        this.trendPct = source["trendPct"];
	        this.sparkline = source["sparkline"];
	        this.volumeHistory = source["volumeHistory"];
	        this.severity = source["severity"];
	        this.pods = source["pods"];
	        this.samples = this.convertValues(source["samples"], LogSample);
	        this.keywords = this.convertValues(source["keywords"], LogWord);
	        this.score = source["score"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EvidenceCard {
	    evidenceId: string;
	    confidence: number;
	    rootEvent: LogTemplate;
	    triggeredLogs: LogTemplate[];
	
	    static createFrom(source: any = {}) {
	        return new EvidenceCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.evidenceId = source["evidenceId"];
	        this.confidence = source["confidence"];
	        this.rootEvent = this.convertValues(source["rootEvent"], LogTemplate);
	        this.triggeredLogs = this.convertValues(source["triggeredLogs"], LogTemplate);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EvidenceBoardPayload {
	    cards: EvidenceCard[];
	    windowMinutes: number;
	    threshold: number;
	    cardCount: number;
	    correlatedLogs: number;
	
	    static createFrom(source: any = {}) {
	        return new EvidenceBoardPayload(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cards = this.convertValues(source["cards"], EvidenceCard);
	        this.windowMinutes = source["windowMinutes"];
	        this.threshold = source["threshold"];
	        this.cardCount = source["cardCount"];
	        this.correlatedLogs = source["correlatedLogs"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HelmReleaseState {
	    name: string;
	    namespace: string;
	    revision: number;
	    status: string;
	    since?: string;
	    chart?: string;
	    description?: string;
	    lastDeployed?: number;
	
	    static createFrom(source: any = {}) {
	        return new HelmReleaseState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.revision = source["revision"];
	        this.status = source["status"];
	        this.since = source["since"];
	        this.chart = source["chart"];
	        this.description = source["description"];
	        this.lastDeployed = source["lastDeployed"];
	    }
	}
	export class HelmUpgradeLink {
	    release: string;
	    namespace?: string;
	    revision: number;
	    chart?: string;
	    values?: string[];
	    valuesTotal?: number;
	
	    static createFrom(source: any = {}) {
	        return new HelmUpgradeLink(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.release = source["release"];
	        this.namespace = source["namespace"];
	        this.revision = source["revision"];
	        this.chart = source["chart"];
	        this.values = source["values"];
	        this.valuesTotal = source["valuesTotal"];
	    }
	}
	export class WorkloadChangeMarker {
	    kind: string;
	    namespace: string;
	    name: string;
	    revision: number;
	    time: string;
	    source: string;
	    summary: string;
	    areas?: string[];
	    objectName?: string;
	    helm?: HelmUpgradeLink;
	
	    static createFrom(source: any = {}) {
	        return new WorkloadChangeMarker(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.revision = source["revision"];
	        this.time = source["time"];
	        this.source = source["source"];
	        this.summary = source["summary"];
	        this.areas = source["areas"];
	        this.objectName = source["objectName"];
	        this.helm = this.convertValues(source["helm"], HelmUpgradeLink);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ScopeTarget {
	    ref: ObjectRef;
	    found: boolean;
	    pods: string[];
	    objects: string[];
	    missing?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ScopeTarget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = this.convertValues(source["ref"], ObjectRef);
	        this.found = source["found"];
	        this.pods = source["pods"];
	        this.objects = source["objects"];
	        this.missing = source["missing"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MetricsSummary {
	    available: boolean;
	    cpuRequestMillicores: number;
	    cpuLimitMillicores: number;
	    cpuUsageMillicores: number;
	    memRequestMi: number;
	    memLimitMi: number;
	    memUsageMi: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new MetricsSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.cpuRequestMillicores = source["cpuRequestMillicores"];
	        this.cpuLimitMillicores = source["cpuLimitMillicores"];
	        this.cpuUsageMillicores = source["cpuUsageMillicores"];
	        this.memRequestMi = source["memRequestMi"];
	        this.memLimitMi = source["memLimitMi"];
	        this.memUsageMi = source["memUsageMi"];
	        this.note = source["note"];
	    }
	}
	export class PermissionCheck {
	    group?: string;
	    resource: string;
	    verb: string;
	    namespace?: string;
	    allowed: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PermissionCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.group = source["group"];
	        this.resource = source["resource"];
	        this.verb = source["verb"];
	        this.namespace = source["namespace"];
	        this.allowed = source["allowed"];
	        this.error = source["error"];
	    }
	}
	export class KeyList {
	    kind: string;
	    name: string;
	    namespace: string;
	    keys: string[];
	
	    static createFrom(source: any = {}) {
	        return new KeyList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.keys = source["keys"];
	    }
	}
	export class ResourceRef {
	    kind: string;
	    name: string;
	    namespace: string;
	    usedBy?: string;
	
	    static createFrom(source: any = {}) {
	        return new ResourceRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.usedBy = source["usedBy"];
	    }
	}
	export class HPASummary {
	    name: string;
	    namespace: string;
	    targetKind: string;
	    targetName: string;
	    minReplicas: number;
	    maxReplicas: number;
	    currentReplicas: number;
	    desiredReplicas: number;
	    atMax: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HPASummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.targetKind = source["targetKind"];
	        this.targetName = source["targetName"];
	        this.minReplicas = source["minReplicas"];
	        this.maxReplicas = source["maxReplicas"];
	        this.currentReplicas = source["currentReplicas"];
	        this.desiredReplicas = source["desiredReplicas"];
	        this.atMax = source["atMax"];
	    }
	}
	export class NodeSummary {
	    name: string;
	    ready: boolean;
	    memoryPressure: boolean;
	    diskPressure: boolean;
	    pidPressure: boolean;
	    unschedulable: boolean;
	    kubeletVersion?: string;
	    conditions?: string[];
	    allocatableCpuMillicores?: number;
	    allocatableMemMi?: number;
	    capacityCpuMillicores?: number;
	    capacityMemMi?: number;
	    requestedCpuMillicores?: number;
	    requestedMemMi?: number;
	    usageCpuMillicores?: number;
	    usageMemMi?: number;
	    usageKnown?: boolean;
	    podCount?: number;
	
	    static createFrom(source: any = {}) {
	        return new NodeSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ready = source["ready"];
	        this.memoryPressure = source["memoryPressure"];
	        this.diskPressure = source["diskPressure"];
	        this.pidPressure = source["pidPressure"];
	        this.unschedulable = source["unschedulable"];
	        this.kubeletVersion = source["kubeletVersion"];
	        this.conditions = source["conditions"];
	        this.allocatableCpuMillicores = source["allocatableCpuMillicores"];
	        this.allocatableMemMi = source["allocatableMemMi"];
	        this.capacityCpuMillicores = source["capacityCpuMillicores"];
	        this.capacityMemMi = source["capacityMemMi"];
	        this.requestedCpuMillicores = source["requestedCpuMillicores"];
	        this.requestedMemMi = source["requestedMemMi"];
	        this.usageCpuMillicores = source["usageCpuMillicores"];
	        this.usageMemMi = source["usageMemMi"];
	        this.usageKnown = source["usageKnown"];
	        this.podCount = source["podCount"];
	    }
	}
	export class LogRecord {
	    podName: string;
	    containerName: string;
	    previous: boolean;
	    lines: string[];
	    truncated: boolean;
	    collectedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new LogRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.podName = source["podName"];
	        this.containerName = source["containerName"];
	        this.previous = source["previous"];
	        this.lines = source["lines"];
	        this.truncated = source["truncated"];
	        this.collectedAt = source["collectedAt"];
	    }
	}
	export class IngressSummary {
	    name: string;
	    namespace: string;
	    hosts?: string[];
	    backends?: string[];
	    className?: string;
	
	    static createFrom(source: any = {}) {
	        return new IngressSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.hosts = source["hosts"];
	        this.backends = source["backends"];
	        this.className = source["className"];
	    }
	}
	export class ServiceSummary {
	    name: string;
	    namespace: string;
	    type: string;
	    clusterIP: string;
	    selector?: string;
	    readyEndpoints: number;
	    totalEndpoints: number;
	    ports?: string[];
	    targetPorts?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ServiceSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.type = source["type"];
	        this.clusterIP = source["clusterIP"];
	        this.selector = source["selector"];
	        this.readyEndpoints = source["readyEndpoints"];
	        this.totalEndpoints = source["totalEndpoints"];
	        this.ports = source["ports"];
	        this.targetPorts = source["targetPorts"];
	    }
	}
	export class JobSummary {
	    name: string;
	    namespace: string;
	    cronJob?: string;
	    active: number;
	    succeeded: number;
	    failed: number;
	    complete?: boolean;
	    createdAt: string;
	    failedReason?: string;
	    failedMessage?: string;
	
	    static createFrom(source: any = {}) {
	        return new JobSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.cronJob = source["cronJob"];
	        this.active = source["active"];
	        this.succeeded = source["succeeded"];
	        this.failed = source["failed"];
	        this.complete = source["complete"];
	        this.createdAt = source["createdAt"];
	        this.failedReason = source["failedReason"];
	        this.failedMessage = source["failedMessage"];
	    }
	}
	export class ReplicaSetSummary {
	    name: string;
	    namespace: string;
	    replicas: number;
	    ready: number;
	    deploymentOwner?: string;
	    createdAt: string;
	    createFailure?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReplicaSetSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.replicas = source["replicas"];
	        this.ready = source["ready"];
	        this.deploymentOwner = source["deploymentOwner"];
	        this.createdAt = source["createdAt"];
	        this.createFailure = source["createFailure"];
	    }
	}
	export class SecretUse {
	    secret: string;
	    use: string;
	    optional?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SecretUse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.secret = source["secret"];
	        this.use = source["use"];
	        this.optional = source["optional"];
	    }
	}
	export class PodSummary {
	    name: string;
	    namespace: string;
	    uid?: string;
	    node?: string;
	    phase: string;
	    ready: boolean;
	    restartCount: number;
	    containers: ContainerStatus[];
	    ownerRefs?: ObjectRef[];
	    labels?: Record<string, string>;
	    annotations?: Record<string, string>;
	    createdAt: string;
	    configMapRefs?: string[];
	    secretRefs?: string[];
	    pvcRefs?: string[];
	    relatedCRDKinds?: string[];
	    unschedulable?: string;
	    nodeSelector?: string;
	    serviceAccount?: string;
	    deleteBy?: string;
	    finalizers?: string[];
	    gracePeriodSeconds?: number;
	    secretUses?: SecretUse[];
	    reason?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new PodSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.uid = source["uid"];
	        this.node = source["node"];
	        this.phase = source["phase"];
	        this.ready = source["ready"];
	        this.restartCount = source["restartCount"];
	        this.containers = this.convertValues(source["containers"], ContainerStatus);
	        this.ownerRefs = this.convertValues(source["ownerRefs"], ObjectRef);
	        this.labels = source["labels"];
	        this.annotations = source["annotations"];
	        this.createdAt = source["createdAt"];
	        this.configMapRefs = source["configMapRefs"];
	        this.secretRefs = source["secretRefs"];
	        this.pvcRefs = source["pvcRefs"];
	        this.relatedCRDKinds = source["relatedCRDKinds"];
	        this.unschedulable = source["unschedulable"];
	        this.nodeSelector = source["nodeSelector"];
	        this.serviceAccount = source["serviceAccount"];
	        this.deleteBy = source["deleteBy"];
	        this.finalizers = source["finalizers"];
	        this.gracePeriodSeconds = source["gracePeriodSeconds"];
	        this.secretUses = this.convertValues(source["secretUses"], SecretUse);
	        this.reason = source["reason"];
	        this.message = source["message"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WorkloadSummary {
	    kind: string;
	    name: string;
	    namespace: string;
	    uid?: string;
	    replicas: number;
	    ready: number;
	    available: number;
	    updated: number;
	    generation: number;
	    observedGeneration: number;
	    selector?: string;
	    conditions?: string[];
	    failedConditions?: string[];
	    labels?: Record<string, string>;
	    annotations?: Record<string, string>;
	    rootOwner?: ObjectRef;
	    strategy?: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkloadSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.uid = source["uid"];
	        this.replicas = source["replicas"];
	        this.ready = source["ready"];
	        this.available = source["available"];
	        this.updated = source["updated"];
	        this.generation = source["generation"];
	        this.observedGeneration = source["observedGeneration"];
	        this.selector = source["selector"];
	        this.conditions = source["conditions"];
	        this.failedConditions = source["failedConditions"];
	        this.labels = source["labels"];
	        this.annotations = source["annotations"];
	        this.rootOwner = this.convertValues(source["rootOwner"], ObjectRef);
	        this.strategy = source["strategy"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MatchedObject {
	    ref: ObjectRef;
	    matchBy: string;
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new MatchedObject(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = this.convertValues(source["ref"], ObjectRef);
	        this.matchBy = source["matchBy"];
	        this.score = source["score"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class KubeContext {
	    context: string;
	    cluster: string;
	    user: string;
	    namespace: string;
	
	    static createFrom(source: any = {}) {
	        return new KubeContext(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = source["context"];
	        this.cluster = source["cluster"];
	        this.user = source["user"];
	        this.namespace = source["namespace"];
	    }
	}
	export class EvidenceBundle {
	    collectedAt: string;
	    kubeContext: KubeContext;
	    namespace: string;
	    query: string;
	    matchedObjects: MatchedObject[];
	    workloads: WorkloadSummary[];
	    pods: PodSummary[];
	    replicaSets: ReplicaSetSummary[];
	    jobs?: JobSummary[];
	    services: ServiceSummary[];
	    ingresses: IngressSummary[];
	    events: EventRecord[];
	    logs: LogRecord[];
	    previousLogs: LogRecord[];
	    nodes: NodeSummary[];
	    nodePods?: PodSummary[];
	    hpas: HPASummary[];
	    configRefs: ResourceRef[];
	    secretRefs: ResourceRef[];
	    pvcRefs: ResourceRef[];
	    keyLists?: KeyList[];
	    nodeOOMEvents?: EventRecord[];
	    permissions: PermissionCheck[];
	    warnings: string[];
	    metrics: MetricsSummary;
	    admissionPerimeter?: AdmissionPerimeterSummary;
	    eventHistory?: EventHistoryCoverage;
	    coverage?: CollectorStatus[];
	    target?: ScopeTarget;
	    workloadChanges?: WorkloadChangeMarker[];
	    helmPending?: HelmReleaseState[];
	
	    static createFrom(source: any = {}) {
	        return new EvidenceBundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.collectedAt = source["collectedAt"];
	        this.kubeContext = this.convertValues(source["kubeContext"], KubeContext);
	        this.namespace = source["namespace"];
	        this.query = source["query"];
	        this.matchedObjects = this.convertValues(source["matchedObjects"], MatchedObject);
	        this.workloads = this.convertValues(source["workloads"], WorkloadSummary);
	        this.pods = this.convertValues(source["pods"], PodSummary);
	        this.replicaSets = this.convertValues(source["replicaSets"], ReplicaSetSummary);
	        this.jobs = this.convertValues(source["jobs"], JobSummary);
	        this.services = this.convertValues(source["services"], ServiceSummary);
	        this.ingresses = this.convertValues(source["ingresses"], IngressSummary);
	        this.events = this.convertValues(source["events"], EventRecord);
	        this.logs = this.convertValues(source["logs"], LogRecord);
	        this.previousLogs = this.convertValues(source["previousLogs"], LogRecord);
	        this.nodes = this.convertValues(source["nodes"], NodeSummary);
	        this.nodePods = this.convertValues(source["nodePods"], PodSummary);
	        this.hpas = this.convertValues(source["hpas"], HPASummary);
	        this.configRefs = this.convertValues(source["configRefs"], ResourceRef);
	        this.secretRefs = this.convertValues(source["secretRefs"], ResourceRef);
	        this.pvcRefs = this.convertValues(source["pvcRefs"], ResourceRef);
	        this.keyLists = this.convertValues(source["keyLists"], KeyList);
	        this.nodeOOMEvents = this.convertValues(source["nodeOOMEvents"], EventRecord);
	        this.permissions = this.convertValues(source["permissions"], PermissionCheck);
	        this.warnings = source["warnings"];
	        this.metrics = this.convertValues(source["metrics"], MetricsSummary);
	        this.admissionPerimeter = this.convertValues(source["admissionPerimeter"], AdmissionPerimeterSummary);
	        this.eventHistory = this.convertValues(source["eventHistory"], EventHistoryCoverage);
	        this.coverage = this.convertValues(source["coverage"], CollectorStatus);
	        this.target = this.convertValues(source["target"], ScopeTarget);
	        this.workloadChanges = this.convertValues(source["workloadChanges"], WorkloadChangeMarker);
	        this.helmPending = this.convertValues(source["helmPending"], HelmReleaseState);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class EvidenceEvent {
	    id: string;
	    timestamp: string;
	    sourceType: string;
	    sourceKind?: string;
	    sourceName?: string;
	    namespace?: string;
	    pod?: string;
	    container?: string;
	    node?: string;
	    severity: string;
	    reason?: string;
	    message: string;
	    raw?: string;
	    fingerprint?: string;
	    count?: number;
	    labels?: Record<string, string>;
	    annotations?: Record<string, string>;
	    confidence: number;
	    relatedObjectRefs?: ObjectRef[];
	    recorded?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EvidenceEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.sourceType = source["sourceType"];
	        this.sourceKind = source["sourceKind"];
	        this.sourceName = source["sourceName"];
	        this.namespace = source["namespace"];
	        this.pod = source["pod"];
	        this.container = source["container"];
	        this.node = source["node"];
	        this.severity = source["severity"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	        this.raw = source["raw"];
	        this.fingerprint = source["fingerprint"];
	        this.count = source["count"];
	        this.labels = source["labels"];
	        this.annotations = source["annotations"];
	        this.confidence = source["confidence"];
	        this.relatedObjectRefs = this.convertValues(source["relatedObjectRefs"], ObjectRef);
	        this.recorded = source["recorded"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FieldDiff {
	    path: string;
	    before?: string;
	    after?: string;
	    kind: string;
	    area?: string;
	
	    static createFrom(source: any = {}) {
	        return new FieldDiff(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.before = source["before"];
	        this.after = source["after"];
	        this.kind = source["kind"];
	        this.area = source["area"];
	    }
	}
	export class GraphEdge {
	    from: string;
	    to: string;
	    relation: string;
	    annotation?: string;
	
	    static createFrom(source: any = {}) {
	        return new GraphEdge(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.relation = source["relation"];
	        this.annotation = source["annotation"];
	    }
	}
	export class GraphNode {
	    id: string;
	    kind: string;
	    name: string;
	    health: string;
	
	    static createFrom(source: any = {}) {
	        return new GraphNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.health = source["health"];
	    }
	}
	
	
	
	export class Hypothesis {
	    label: string;
	    category: string;
	    confidence: number;
	    leading: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Hypothesis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.category = source["category"];
	        this.confidence = source["confidence"];
	        this.leading = source["leading"];
	    }
	}
	export class HypothesisTransition {
	    from: string;
	    to: string;
	    confDelta: number;
	
	    static createFrom(source: any = {}) {
	        return new HypothesisTransition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.confDelta = source["confDelta"];
	    }
	}
	export class Incident {
	    start: string;
	    end: string;
	    leadingReason: string;
	    severity: string;
	    count: number;
	    objects?: ObjectRef[];
	    recovered: boolean;
	    recorded?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Incident(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = source["start"];
	        this.end = source["end"];
	        this.leadingReason = source["leadingReason"];
	        this.severity = source["severity"];
	        this.count = source["count"];
	        this.objects = this.convertValues(source["objects"], ObjectRef);
	        this.recovered = source["recovered"];
	        this.recorded = source["recorded"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class InvestigableType {
	    group: string;
	    resource: string;
	    kind?: string;
	    collector: string;
	    custom?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InvestigableType(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.group = source["group"];
	        this.resource = source["resource"];
	        this.kind = source["kind"];
	        this.collector = source["collector"];
	        this.custom = source["custom"];
	    }
	}
	export class LogPatternsWindow {
	    lineCount: number;
	    totalLogs: number;
	    patternCount: number;
	    podCount: number;
	    scope: string;
	    histMax: number;
	    wordModel?: string;
	    templateModel?: string;
	
	    static createFrom(source: any = {}) {
	        return new LogPatternsWindow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lineCount = source["lineCount"];
	        this.totalLogs = source["totalLogs"];
	        this.patternCount = source["patternCount"];
	        this.podCount = source["podCount"];
	        this.scope = source["scope"];
	        this.histMax = source["histMax"];
	        this.wordModel = source["wordModel"];
	        this.templateModel = source["templateModel"];
	    }
	}
	export class LogSeverityHist {
	    fatal: number;
	    error: number;
	    warn: number;
	    info: number;
	    debug: number;
	    trace: number;
	
	    static createFrom(source: any = {}) {
	        return new LogSeverityHist(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fatal = source["fatal"];
	        this.error = source["error"];
	        this.warn = source["warn"];
	        this.info = source["info"];
	        this.debug = source["debug"];
	        this.trace = source["trace"];
	    }
	}
	export class LogAttribute {
	    rank: number;
	    key: string;
	    count: number;
	    tf: number;
	    idf: number;
	    lift: number;
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new LogAttribute(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rank = source["rank"];
	        this.key = source["key"];
	        this.count = source["count"];
	        this.tf = source["tf"];
	        this.idf = source["idf"];
	        this.lift = source["lift"];
	        this.score = source["score"];
	    }
	}
	export class LogPatterns {
	    templates: LogTemplate[];
	    words: LogWord[];
	    attributes: LogAttribute[];
	    severity: LogSeverityHist;
	    histogram: number[];
	    window: LogPatternsWindow;
	    eventTemplates?: LogTemplate[];
	    eventWords?: LogWord[];
	    eventReasons?: LogAttribute[];
	    eventSeverity?: LogSeverityHist;
	    eventHistogram?: number[];
	    eventWindow?: LogPatternsWindow;
	    evidenceBoard?: EvidenceBoardPayload;
	
	    static createFrom(source: any = {}) {
	        return new LogPatterns(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.templates = this.convertValues(source["templates"], LogTemplate);
	        this.words = this.convertValues(source["words"], LogWord);
	        this.attributes = this.convertValues(source["attributes"], LogAttribute);
	        this.severity = this.convertValues(source["severity"], LogSeverityHist);
	        this.histogram = source["histogram"];
	        this.window = this.convertValues(source["window"], LogPatternsWindow);
	        this.eventTemplates = this.convertValues(source["eventTemplates"], LogTemplate);
	        this.eventWords = this.convertValues(source["eventWords"], LogWord);
	        this.eventReasons = this.convertValues(source["eventReasons"], LogAttribute);
	        this.eventSeverity = this.convertValues(source["eventSeverity"], LogSeverityHist);
	        this.eventHistogram = source["eventHistogram"];
	        this.eventWindow = this.convertValues(source["eventWindow"], LogPatternsWindow);
	        this.evidenceBoard = this.convertValues(source["evidenceBoard"], EvidenceBoardPayload);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StreamCounters {
	    eventsIngested: number;
	    logsIngested: number;
	    objectChanges: number;
	    metricSamples: number;
	    lastEventAt: string;
	
	    static createFrom(source: any = {}) {
	        return new StreamCounters(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eventsIngested = source["eventsIngested"];
	        this.logsIngested = source["logsIngested"];
	        this.objectChanges = source["objectChanges"];
	        this.metricSamples = source["metricSamples"];
	        this.lastEventAt = source["lastEventAt"];
	    }
	}
	export class PinnedChange {
	    change: WorkloadChangeMarker;
	    text: string;
	    beforeIncident?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PinnedChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.change = this.convertValues(source["change"], WorkloadChangeMarker);
	        this.text = source["text"];
	        this.beforeIncident = source["beforeIncident"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Problem {
	    object: string;
	    severity: string;
	    state: string;
	    facts?: string[];
	    pods?: number;
	    unready?: number;
	    restarts?: number;
	    rules: string[];
	
	    static createFrom(source: any = {}) {
	        return new Problem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.object = source["object"];
	        this.severity = source["severity"];
	        this.state = source["state"];
	        this.facts = source["facts"];
	        this.pods = source["pods"];
	        this.unready = source["unready"];
	        this.restarts = source["restarts"];
	        this.rules = source["rules"];
	    }
	}
	export class Signal {
	    id: string;
	    label: string;
	    severity: string;
	    strength: string;
	    source?: string;
	    count?: number;
	    score: number;
	    confidence?: number;
	    evidence: string;
	    objectRef?: ObjectRef;
	
	    static createFrom(source: any = {}) {
	        return new Signal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.severity = source["severity"];
	        this.strength = source["strength"];
	        this.source = source["source"];
	        this.count = source["count"];
	        this.score = source["score"];
	        this.confidence = source["confidence"];
	        this.evidence = source["evidence"];
	        this.objectRef = this.convertValues(source["objectRef"], ObjectRef);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Verdict {
	    status: string;
	    leadingSignal?: string;
	    likelyTrigger: string;
	    confidence: number;
	    summary: string;
	    strongSignals: Signal[];
	    mediumSignals: Signal[];
	    weakSignals: Signal[];
	    affectedObjects: ObjectRef[];
	    affectedPods?: string[];
	    affectedServices?: string[];
	    recommendedNextChecks: string[];
	    missingDataWarnings?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Verdict(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.leadingSignal = source["leadingSignal"];
	        this.likelyTrigger = source["likelyTrigger"];
	        this.confidence = source["confidence"];
	        this.summary = source["summary"];
	        this.strongSignals = this.convertValues(source["strongSignals"], Signal);
	        this.mediumSignals = this.convertValues(source["mediumSignals"], Signal);
	        this.weakSignals = this.convertValues(source["weakSignals"], Signal);
	        this.affectedObjects = this.convertValues(source["affectedObjects"], ObjectRef);
	        this.affectedPods = source["affectedPods"];
	        this.affectedServices = source["affectedServices"];
	        this.recommendedNextChecks = source["recommendedNextChecks"];
	        this.missingDataWarnings = source["missingDataWarnings"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TimelineEvent {
	    timestamp: string;
	    type: string;
	    severity: string;
	    sourceKind: string;
	    sourceName: string;
	    namespace: string;
	    message: string;
	    reason?: string;
	    involvedObject: ObjectRef;
	    confidence: number;
	    evidenceRefs: string[];
	
	    static createFrom(source: any = {}) {
	        return new TimelineEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.type = source["type"];
	        this.severity = source["severity"];
	        this.sourceKind = source["sourceKind"];
	        this.sourceName = source["sourceName"];
	        this.namespace = source["namespace"];
	        this.message = source["message"];
	        this.reason = source["reason"];
	        this.involvedObject = this.convertValues(source["involvedObject"], ObjectRef);
	        this.confidence = source["confidence"];
	        this.evidenceRefs = source["evidenceRefs"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WorkloadGraph {
	    nodes: GraphNode[];
	    edges: GraphEdge[];
	    health: string;
	    healthByNode?: Record<string, string>;
	    propagationPath: string[];
	
	    static createFrom(source: any = {}) {
	        return new WorkloadGraph(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodes = this.convertValues(source["nodes"], GraphNode);
	        this.edges = this.convertValues(source["edges"], GraphEdge);
	        this.health = source["health"];
	        this.healthByNode = source["healthByNode"];
	        this.propagationPath = source["propagationPath"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RecentChange {
	    revisionFrom?: string;
	    revisionTo?: string;
	    deployedAt?: string;
	    image?: string;
	    helmRelease?: string;
	    helmRevision?: string;
	    gitSHA?: string;
	    syncState?: string;
	    rolloutStatus?: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.revisionFrom = source["revisionFrom"];
	        this.revisionTo = source["revisionTo"];
	        this.deployedAt = source["deployedAt"];
	        this.image = source["image"];
	        this.helmRelease = source["helmRelease"];
	        this.helmRevision = source["helmRevision"];
	        this.gitSHA = source["gitSHA"];
	        this.syncState = source["syncState"];
	        this.rolloutStatus = source["rolloutStatus"];
	    }
	}
	export class NamespaceScope {
	    allNamespaces: boolean;
	    namespaces?: string[];
	    primary: string;
	
	    static createFrom(source: any = {}) {
	        return new NamespaceScope(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.allNamespaces = source["allNamespaces"];
	        this.namespaces = source["namespaces"];
	        this.primary = source["primary"];
	    }
	}
	export class InvestigationState {
	    collectedAt: string;
	    lastUpdatedAt: string;
	    mode: string;
	    kubeContext: KubeContext;
	    namespaceScope: NamespaceScope;
	    query: string;
	    window: number;
	    tailLines: number;
	    matchedObjects: MatchedObject[];
	    scope?: investigation.InvestigationScope;
	    recentChange?: RecentChange;
	    snapshot: EvidenceBundle;
	    workloadGraph: WorkloadGraph;
	    timeline: TimelineEvent[];
	    liveEvidence: EvidenceEvent[];
	    verdict: Verdict;
	    hypothesis: string;
	    hypothesisLabel: string;
	    hypothesisReasons: string[];
	    hypothesisStatus?: string;
	    hypothesisAlternatives?: Hypothesis[];
	    confidenceTrend?: string;
	    causalChain?: string[];
	    incidents?: Incident[];
	    problems?: Problem[];
	    headline?: string;
	    pinnedChange?: PinnedChange;
	    nextChecks?: string[];
	    fixActions?: string[];
	    lastTransition?: HypothesisTransition;
	    correlation: string[];
	    permissions: PermissionCheck[];
	    warnings: string[];
	    activeWatches: ActiveWatch[];
	    expectedWatches: number;
	    watchNote?: string;
	    counters: StreamCounters;
	    droppedEvidence: number;
	    hypothesisChanges: number;
	    paused: boolean;
	    logPatterns?: LogPatterns;
	    admissionPerimeter?: AdmissionPerimeterSummary;
	
	    static createFrom(source: any = {}) {
	        return new InvestigationState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.collectedAt = source["collectedAt"];
	        this.lastUpdatedAt = source["lastUpdatedAt"];
	        this.mode = source["mode"];
	        this.kubeContext = this.convertValues(source["kubeContext"], KubeContext);
	        this.namespaceScope = this.convertValues(source["namespaceScope"], NamespaceScope);
	        this.query = source["query"];
	        this.window = source["window"];
	        this.tailLines = source["tailLines"];
	        this.matchedObjects = this.convertValues(source["matchedObjects"], MatchedObject);
	        this.scope = this.convertValues(source["scope"], investigation.InvestigationScope);
	        this.recentChange = this.convertValues(source["recentChange"], RecentChange);
	        this.snapshot = this.convertValues(source["snapshot"], EvidenceBundle);
	        this.workloadGraph = this.convertValues(source["workloadGraph"], WorkloadGraph);
	        this.timeline = this.convertValues(source["timeline"], TimelineEvent);
	        this.liveEvidence = this.convertValues(source["liveEvidence"], EvidenceEvent);
	        this.verdict = this.convertValues(source["verdict"], Verdict);
	        this.hypothesis = source["hypothesis"];
	        this.hypothesisLabel = source["hypothesisLabel"];
	        this.hypothesisReasons = source["hypothesisReasons"];
	        this.hypothesisStatus = source["hypothesisStatus"];
	        this.hypothesisAlternatives = this.convertValues(source["hypothesisAlternatives"], Hypothesis);
	        this.confidenceTrend = source["confidenceTrend"];
	        this.causalChain = source["causalChain"];
	        this.incidents = this.convertValues(source["incidents"], Incident);
	        this.problems = this.convertValues(source["problems"], Problem);
	        this.headline = source["headline"];
	        this.pinnedChange = this.convertValues(source["pinnedChange"], PinnedChange);
	        this.nextChecks = source["nextChecks"];
	        this.fixActions = source["fixActions"];
	        this.lastTransition = this.convertValues(source["lastTransition"], HypothesisTransition);
	        this.correlation = source["correlation"];
	        this.permissions = this.convertValues(source["permissions"], PermissionCheck);
	        this.warnings = source["warnings"];
	        this.activeWatches = this.convertValues(source["activeWatches"], ActiveWatch);
	        this.expectedWatches = source["expectedWatches"];
	        this.watchNote = source["watchNote"];
	        this.counters = this.convertValues(source["counters"], StreamCounters);
	        this.droppedEvidence = source["droppedEvidence"];
	        this.hypothesisChanges = source["hypothesisChanges"];
	        this.paused = source["paused"];
	        this.logPatterns = this.convertValues(source["logPatterns"], LogPatterns);
	        this.admissionPerimeter = this.convertValues(source["admissionPerimeter"], AdmissionPerimeterSummary);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class ResourceCount {
	    state: string;
	    count?: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ResourceCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.count = source["count"];
	        this.error = source["error"];
	    }
	}
	export class ResourcePermissions {
	    get?: boolean;
	    list?: boolean;
	    watch?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ResourcePermissions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.get = source["get"];
	        this.list = source["list"];
	        this.watch = source["watch"];
	    }
	}
	export class KubernetesResourceDescriptor {
	    id: string;
	    group: string;
	    version: string;
	    apiVersion: string;
	    resource: string;
	    kind: string;
	    namespaced: boolean;
	    shortNames: string[];
	    supportedVerbs: string[];
	    permissions: ResourcePermissions;
	    source: string;
	    accessState: string;
	    discovered: boolean;
	    count?: ResourceCount;
	
	    static createFrom(source: any = {}) {
	        return new KubernetesResourceDescriptor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.group = source["group"];
	        this.version = source["version"];
	        this.apiVersion = source["apiVersion"];
	        this.resource = source["resource"];
	        this.kind = source["kind"];
	        this.namespaced = source["namespaced"];
	        this.shortNames = source["shortNames"];
	        this.supportedVerbs = source["supportedVerbs"];
	        this.permissions = this.convertValues(source["permissions"], ResourcePermissions);
	        this.source = source["source"];
	        this.accessState = source["accessState"];
	        this.discovered = source["discovered"];
	        this.count = this.convertValues(source["count"], ResourceCount);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	export class PodRevision {
	    ownerKind?: string;
	    ownerName?: string;
	    revision?: number;
	    currentRevision?: number;
	    behind?: boolean;
	    behindSummary?: string;
	    currentSince?: string;
	    accessState: string;
	    accessMessage?: string;
	
	    static createFrom(source: any = {}) {
	        return new PodRevision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ownerKind = source["ownerKind"];
	        this.ownerName = source["ownerName"];
	        this.revision = source["revision"];
	        this.currentRevision = source["currentRevision"];
	        this.behind = source["behind"];
	        this.behindSummary = source["behindSummary"];
	        this.currentSince = source["currentSince"];
	        this.accessState = source["accessState"];
	        this.accessMessage = source["accessMessage"];
	    }
	}
	
	
	
	
	export class ResourceCatalog {
	    context: string;
	    cluster: string;
	    namespace: string;
	    // Go type: time
	    generatedAt: any;
	    discoveryDurationMs: number;
	    authDurationMs: number;
	    resources: KubernetesResourceDescriptor[];
	    namespaced: KubernetesResourceDescriptor[];
	    extensions: KubernetesResourceDescriptor[];
	    clusterScoped: KubernetesResourceDescriptor[];
	    failedGroups?: string[];
	    allNamespaces?: boolean;
	    namespaces?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ResourceCatalog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = source["context"];
	        this.cluster = source["cluster"];
	        this.namespace = source["namespace"];
	        this.generatedAt = this.convertValues(source["generatedAt"], null);
	        this.discoveryDurationMs = source["discoveryDurationMs"];
	        this.authDurationMs = source["authDurationMs"];
	        this.resources = this.convertValues(source["resources"], KubernetesResourceDescriptor);
	        this.namespaced = this.convertValues(source["namespaced"], KubernetesResourceDescriptor);
	        this.extensions = this.convertValues(source["extensions"], KubernetesResourceDescriptor);
	        this.clusterScoped = this.convertValues(source["clusterScoped"], KubernetesResourceDescriptor);
	        this.failedGroups = source["failedGroups"];
	        this.allNamespaces = source["allNamespaces"];
	        this.namespaces = source["namespaces"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class RevisionYAML {
	    revision: number;
	    objectName?: string;
	    time: string;
	    yaml: string;
	
	    static createFrom(source: any = {}) {
	        return new RevisionYAML(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.revision = source["revision"];
	        this.objectName = source["objectName"];
	        this.time = source["time"];
	        this.yaml = source["yaml"];
	    }
	}
	export class RevisionCompare {
	    kind: string;
	    namespace: string;
	    name: string;
	    from: RevisionYAML;
	    to: RevisionYAML;
	    accessState: string;
	    accessMessage?: string;
	    redacted?: number;
	
	    static createFrom(source: any = {}) {
	        return new RevisionCompare(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.from = this.convertValues(source["from"], RevisionYAML);
	        this.to = this.convertValues(source["to"], RevisionYAML);
	        this.accessState = source["accessState"];
	        this.accessMessage = source["accessMessage"];
	        this.redacted = source["redacted"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	
	export class TargetGroup {
	    kind: string;
	    collector: string;
	    custom?: boolean;
	    names: string[];
	
	    static createFrom(source: any = {}) {
	        return new TargetGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.collector = source["collector"];
	        this.custom = source["custom"];
	        this.names = source["names"];
	    }
	}
	export class TargetList {
	    groups: TargetGroup[];
	    unavailable?: CollectorStatus[];
	
	    static createFrom(source: any = {}) {
	        return new TargetList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groups = this.convertValues(source["groups"], TargetGroup);
	        this.unavailable = this.convertValues(source["unavailable"], CollectorStatus);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class WorkloadChange {
	    revision: number;
	    time: string;
	    source: string;
	    actor?: string;
	    changeCause?: string;
	    summary: string;
	    diffs?: FieldDiff[];
	    rollbackTo?: number;
	    helmRevision?: number;
	    current?: boolean;
	    objectName?: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkloadChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.revision = source["revision"];
	        this.time = source["time"];
	        this.source = source["source"];
	        this.actor = source["actor"];
	        this.changeCause = source["changeCause"];
	        this.summary = source["summary"];
	        this.diffs = this.convertValues(source["diffs"], FieldDiff);
	        this.rollbackTo = source["rollbackTo"];
	        this.helmRevision = source["helmRevision"];
	        this.current = source["current"];
	        this.objectName = source["objectName"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class WorkloadChanges {
	    kind: string;
	    namespace: string;
	    name: string;
	    uid?: string;
	    generation?: number;
	    changes: WorkloadChange[];
	    currentRevision?: number;
	    lastChangedAt?: string;
	    historyLimit?: number;
	    helmRelease?: string;
	    accessState: string;
	    accessMessage?: string;
	    helmNote?: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkloadChanges(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.uid = source["uid"];
	        this.generation = source["generation"];
	        this.changes = this.convertValues(source["changes"], WorkloadChange);
	        this.currentRevision = source["currentRevision"];
	        this.lastChangedAt = source["lastChangedAt"];
	        this.historyLimit = source["historyLimit"];
	        this.helmRelease = source["helmRelease"];
	        this.accessState = source["accessState"];
	        this.accessMessage = source["accessMessage"];
	        this.helmNote = source["helmNote"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}

export namespace reach {
	
	export class ChoicePort {
	    port: number;
	    name?: string;
	    protocol: string;
	
	    static createFrom(source: any = {}) {
	        return new ChoicePort(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	        this.name = source["name"];
	        this.protocol = source["protocol"];
	    }
	}
	export class Choice {
	    kind: string;
	    name: string;
	    ports: ChoicePort[];
	
	    static createFrom(source: any = {}) {
	        return new Choice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.ports = this.convertValues(source["ports"], ChoicePort);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Choices {
	    items: Choice[];
	    unlisted: string[];
	
	    static createFrom(source: any = {}) {
	        return new Choices(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], Choice);
	        this.unlisted = source["unlisted"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Endpoint {
	    kind: string;
	    name: string;
	    namespace: string;
	    pods?: string[];
	    pod_count?: number;
	
	    static createFrom(source: any = {}) {
	        return new Endpoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.pods = source["pods"];
	        this.pod_count = source["pod_count"];
	    }
	}
	export class Step {
	    name: string;
	    status: string;
	    detail: string;
	    objects?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Step(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.status = source["status"];
	        this.detail = source["detail"];
	        this.objects = source["objects"];
	    }
	}
	export class Result {
	    from: Endpoint;
	    to: Endpoint;
	    port: string;
	    protocol: string;
	    verdict: string;
	    summary: string;
	    steps: Step[];
	    caveats?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = this.convertValues(source["from"], Endpoint);
	        this.to = this.convertValues(source["to"], Endpoint);
	        this.port = source["port"];
	        this.protocol = source["protocol"];
	        this.verdict = source["verdict"];
	        this.summary = source["summary"];
	        this.steps = this.convertValues(source["steps"], Step);
	        this.caveats = source["caveats"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace render {
	
	export class GraphStep {
	    id: string;
	    kind: string;
	    name: string;
	    label: string;
	    health: string;
	    relation?: string;
	
	    static createFrom(source: any = {}) {
	        return new GraphStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.label = source["label"];
	        this.health = source["health"];
	        this.relation = source["relation"];
	    }
	}
	export class LayoutNode {
	    id: string;
	    kind: string;
	    name: string;
	    health: string;
	    x: number;
	    y: number;
	
	    static createFrom(source: any = {}) {
	        return new LayoutNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.health = source["health"];
	        this.x = source["x"];
	        this.y = source["y"];
	    }
	}
	export class GraphLayout {
	    nodes: LayoutNode[];
	    edges: model.GraphEdge[];
	    steps: GraphStep[];
	    width: number;
	    height: number;
	
	    static createFrom(source: any = {}) {
	        return new GraphLayout(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodes = this.convertValues(source["nodes"], LayoutNode);
	        this.edges = this.convertValues(source["edges"], model.GraphEdge);
	        this.steps = this.convertValues(source["steps"], GraphStep);
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}

export namespace update {
	
	export class Placement {
	    misplaced: boolean;
	    where?: string;
	    source?: string;
	    original?: string;
	    target?: string;
	    version?: string;
	    installedVersion?: string;
	    action?: string;
	    brewCommand?: string;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new Placement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.misplaced = source["misplaced"];
	        this.where = source["where"];
	        this.source = source["source"];
	        this.original = source["original"];
	        this.target = source["target"];
	        this.version = source["version"];
	        this.installedVersion = source["installedVersion"];
	        this.action = source["action"];
	        this.brewCommand = source["brewCommand"];
	        this.note = source["note"];
	    }
	}
	export class Result {
	    currentVersion: string;
	    latestVersion: string;
	    updateAvailable: boolean;
	    channel: string;
	    upgradeCommand?: string;
	    releaseURL: string;
	    downloadURL?: string;
	    checksumsURL?: string;
	    canSelfUpdate: boolean;
	    selfUpdateNote?: string;
	    message: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.updateAvailable = source["updateAvailable"];
	        this.channel = source["channel"];
	        this.upgradeCommand = source["upgradeCommand"];
	        this.releaseURL = source["releaseURL"];
	        this.downloadURL = source["downloadURL"];
	        this.checksumsURL = source["checksumsURL"];
	        this.canSelfUpdate = source["canSelfUpdate"];
	        this.selfUpdateNote = source["selfUpdateNote"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}

}

export namespace version {
	
	export class Info {
	    version: string;
	    commit: string;
	    date: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.commit = source["commit"];
	        this.date = source["date"];
	    }
	}

}

