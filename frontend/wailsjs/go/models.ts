export namespace gorm {
	
	export class DeletedAt {
	    // Go type: time
	    Time: any;
	    Valid: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DeletedAt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = this.convertValues(source["Time"], null);
	        this.Valid = source["Valid"];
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

export namespace llm {
	
	export class DecisionLog {
	    id: number;
	    seq: number;
	    kind: string;
	    year: number;
	    month: number;
	    actor_kind?: string;
	    actor_id?: number;
	    actor_name?: string;
	    candidates_json?: string;
	    factors_json?: string;
	    scores_json?: string;
	    final_choice: number;
	    source?: string;
	    shadow_choice?: number;
	    config_level?: string;
	    config_source?: string;
	    config_context?: string;
	    level?: string;
	    model?: string;
	    prompt_hash?: string;
	    validation?: string;
	    latency_ms?: number;
	    prompt_tokens?: number;
	    completion_tokens?: number;
	    // Go type: time
	    created_at: any;
	
	    static createFrom(source: any = {}) {
	        return new DecisionLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.seq = source["seq"];
	        this.kind = source["kind"];
	        this.year = source["year"];
	        this.month = source["month"];
	        this.actor_kind = source["actor_kind"];
	        this.actor_id = source["actor_id"];
	        this.actor_name = source["actor_name"];
	        this.candidates_json = source["candidates_json"];
	        this.factors_json = source["factors_json"];
	        this.scores_json = source["scores_json"];
	        this.final_choice = source["final_choice"];
	        this.source = source["source"];
	        this.shadow_choice = source["shadow_choice"];
	        this.config_level = source["config_level"];
	        this.config_source = source["config_source"];
	        this.config_context = source["config_context"];
	        this.level = source["level"];
	        this.model = source["model"];
	        this.prompt_hash = source["prompt_hash"];
	        this.validation = source["validation"];
	        this.latency_ms = source["latency_ms"];
	        this.prompt_tokens = source["prompt_tokens"];
	        this.completion_tokens = source["completion_tokens"];
	        this.created_at = this.convertValues(source["created_at"], null);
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

export namespace model {
	
	export class StoryEvent {
	    id: string;
	    category: string;
	    title: string;
	    description: string;
	    type: string;
	    fire_mode?: string;
	    silo_id?: number;
	    silo_name?: string;
	
	    static createFrom(source: any = {}) {
	        return new StoryEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.category = source["category"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.type = source["type"];
	        this.fire_mode = source["fire_mode"];
	        this.silo_id = source["silo_id"];
	        this.silo_name = source["silo_name"];
	    }
	}
	export class ActionResult {
	    executed: boolean;
	    message: string;
	    failed?: boolean;
	    spawned_consequence_ids?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ActionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.executed = source["executed"];
	        this.message = source["message"];
	        this.failed = source["failed"];
	        this.spawned_consequence_ids = source["spawned_consequence_ids"];
	    }
	}
	export class RumorView {
	    silo_id: number;
	    name: string;
	    status: string;
	    last_confirmed: number;
	    signal_source: string;
	    rebellion_band?: string;
	    population_band?: string;
	
	    static createFrom(source: any = {}) {
	        return new RumorView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.silo_id = source["silo_id"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.last_confirmed = source["last_confirmed"];
	        this.signal_source = source["signal_source"];
	        this.rebellion_band = source["rebellion_band"];
	        this.population_band = source["population_band"];
	    }
	}
	export class WorldSiloRef {
	    id: number;
	    name: string;
	    is_player: boolean;
	    is_station: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WorldSiloRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.is_player = source["is_player"];
	        this.is_station = source["is_station"];
	    }
	}
	export class Silo1Operation {
	    id: number;
	    target_silo_id?: number;
	    action_id: string;
	    label: string;
	    status: string;
	    start_year: number;
	    start_month: number;
	    due_year: number;
	    due_month: number;
	    effect: string;
	    trace_suspicion: number;
	    resolution?: string;
	    applied_year?: number;
	    applied_month?: number;
	
	    static createFrom(source: any = {}) {
	        return new Silo1Operation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.target_silo_id = source["target_silo_id"];
	        this.action_id = source["action_id"];
	        this.label = source["label"];
	        this.status = source["status"];
	        this.start_year = source["start_year"];
	        this.start_month = source["start_month"];
	        this.due_year = source["due_year"];
	        this.due_month = source["due_month"];
	        this.effect = source["effect"];
	        this.trace_suspicion = source["trace_suspicion"];
	        this.resolution = source["resolution"];
	        this.applied_year = source["applied_year"];
	        this.applied_month = source["applied_month"];
	    }
	}
	export class WorldPacing {
	    resource_rate: number;
	    ideology_rate: number;
	    political_rate: number;
	    action_rate: number;
	    demography_rate: number;
	
	    static createFrom(source: any = {}) {
	        return new WorldPacing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.resource_rate = source["resource_rate"];
	        this.ideology_rate = source["ideology_rate"];
	        this.political_rate = source["political_rate"];
	        this.action_rate = source["action_rate"];
	        this.demography_rate = source["demography_rate"];
	    }
	}
	export class WorldView {
	    id: number;
	    seed: number;
	    current_year: number;
	    current_month: number;
	    player_silo_id: number;
	    progress_stage: string;
	    pacing: WorldPacing;
	    silo1_alive: boolean;
	    silo1_simulated: boolean;
	    silo1_departments?: string[];
	    silo1_last_report?: string;
	    silo1_exposure: number;
	    silo1_counterintel_stage: number;
	    silo1_operations?: Silo1Operation[];
	    station_silo_id?: number;
	    station_last_report?: string;
	    station_exposure: number;
	    station_counterintel_stage: number;
	    station_operations?: Silo1Operation[];
	    silos: WorldSiloRef[];
	    neighbors?: RumorView[];
	    stewardship_enabled?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WorldView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.seed = source["seed"];
	        this.current_year = source["current_year"];
	        this.current_month = source["current_month"];
	        this.player_silo_id = source["player_silo_id"];
	        this.progress_stage = source["progress_stage"];
	        this.pacing = this.convertValues(source["pacing"], WorldPacing);
	        this.silo1_alive = source["silo1_alive"];
	        this.silo1_simulated = source["silo1_simulated"];
	        this.silo1_departments = source["silo1_departments"];
	        this.silo1_last_report = source["silo1_last_report"];
	        this.silo1_exposure = source["silo1_exposure"];
	        this.silo1_counterintel_stage = source["silo1_counterintel_stage"];
	        this.silo1_operations = this.convertValues(source["silo1_operations"], Silo1Operation);
	        this.station_silo_id = source["station_silo_id"];
	        this.station_last_report = source["station_last_report"];
	        this.station_exposure = source["station_exposure"];
	        this.station_counterintel_stage = source["station_counterintel_stage"];
	        this.station_operations = this.convertValues(source["station_operations"], Silo1Operation);
	        this.silos = this.convertValues(source["silos"], WorldSiloRef);
	        this.neighbors = this.convertValues(source["neighbors"], RumorView);
	        this.stewardship_enabled = source["stewardship_enabled"];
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
	export class PlayerActionMeta {
	    id: string;
	    source: string;
	    event_id?: string;
	    label: string;
	    description: string;
	    group: string;
	    action_type: string;
	    target_type: string;
	    ap_cost: number;
	    duration_months: number;
	    enabled: boolean;
	    visibility: string;
	    disabled_reason?: string;
	    unavailable_behavior?: string;
	
	    static createFrom(source: any = {}) {
	        return new PlayerActionMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.source = source["source"];
	        this.event_id = source["event_id"];
	        this.label = source["label"];
	        this.description = source["description"];
	        this.group = source["group"];
	        this.action_type = source["action_type"];
	        this.target_type = source["target_type"];
	        this.ap_cost = source["ap_cost"];
	        this.duration_months = source["duration_months"];
	        this.enabled = source["enabled"];
	        this.visibility = source["visibility"];
	        this.disabled_reason = source["disabled_reason"];
	        this.unavailable_behavior = source["unavailable_behavior"];
	    }
	}
	export class AgentStats {
	    avg_connection: number;
	    ambition: number;
	    influence: number;
	    political_prestige: number;
	    ap_base_recovery: number;
	    ap_prestige_bonus: number;
	    ap_total_recovery: number;
	    ap_max: number;
	    propaganda_level: number;
	    propaganda_multiplier: number;
	    rebellion_base_effect: number;
	    is_faction_leader: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AgentStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.avg_connection = source["avg_connection"];
	        this.ambition = source["ambition"];
	        this.influence = source["influence"];
	        this.political_prestige = source["political_prestige"];
	        this.ap_base_recovery = source["ap_base_recovery"];
	        this.ap_prestige_bonus = source["ap_prestige_bonus"];
	        this.ap_total_recovery = source["ap_total_recovery"];
	        this.ap_max = source["ap_max"];
	        this.propaganda_level = source["propaganda_level"];
	        this.propaganda_multiplier = source["propaganda_multiplier"];
	        this.rebellion_base_effect = source["rebellion_base_effect"];
	        this.is_faction_leader = source["is_faction_leader"];
	    }
	}
	export class Connection {
	    id: number;
	    agent_id: number;
	    profession_id: number;
	    value: number;
	
	    static createFrom(source: any = {}) {
	        return new Connection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.agent_id = source["agent_id"];
	        this.profession_id = source["profession_id"];
	        this.value = source["value"];
	    }
	}
	export class Agent {
	    id: number;
	    user_id: number;
	    silo_id: number;
	    station_silo_id?: number;
	    name: string;
	    profession: string;
	    traits: string[];
	    ambition: number;
	    influence: number;
	    action_points: number;
	    propaganda_level: number;
	    suspicion_level: number;
	    suspicion_warning_band?: number;
	    faction_id?: number;
	    connections: Connection[];
	    known_fragments: string[];
	    beliefs?: FactBelief[];
	    relics?: Relic[];
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Agent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.user_id = source["user_id"];
	        this.silo_id = source["silo_id"];
	        this.station_silo_id = source["station_silo_id"];
	        this.name = source["name"];
	        this.profession = source["profession"];
	        this.traits = source["traits"];
	        this.ambition = source["ambition"];
	        this.influence = source["influence"];
	        this.action_points = source["action_points"];
	        this.propaganda_level = source["propaganda_level"];
	        this.suspicion_level = source["suspicion_level"];
	        this.suspicion_warning_band = source["suspicion_warning_band"];
	        this.faction_id = source["faction_id"];
	        this.connections = this.convertValues(source["connections"], Connection);
	        this.known_fragments = source["known_fragments"];
	        this.beliefs = this.convertValues(source["beliefs"], FactBelief);
	        this.relics = this.convertValues(source["relics"], Relic);
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class Faction {
	    id: number;
	    silo_id: number;
	    name: string;
	    signature: string;
	    tags: string[];
	    tag_stats?: Record<string, number>;
	    member_count: number;
	    representative_kind?: string;
	    representative_id: number;
	    representative_cohort_id?: number;
	    representative_name: string;
	    founder_kind?: string;
	    founder_id: number;
	    founded_year: number;
	    founded_month: number;
	    influence: number;
	    cohesion: number;
	    prestige: number;
	    is_public: boolean;
	    stance?: string;
	    memory?: string[];
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Faction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.silo_id = source["silo_id"];
	        this.name = source["name"];
	        this.signature = source["signature"];
	        this.tags = source["tags"];
	        this.tag_stats = source["tag_stats"];
	        this.member_count = source["member_count"];
	        this.representative_kind = source["representative_kind"];
	        this.representative_id = source["representative_id"];
	        this.representative_cohort_id = source["representative_cohort_id"];
	        this.representative_name = source["representative_name"];
	        this.founder_kind = source["founder_kind"];
	        this.founder_id = source["founder_id"];
	        this.founded_year = source["founded_year"];
	        this.founded_month = source["founded_month"];
	        this.influence = source["influence"];
	        this.cohesion = source["cohesion"];
	        this.prestige = source["prestige"];
	        this.is_public = source["is_public"];
	        this.stance = source["stance"];
	        this.memory = source["memory"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class Resident {
	    id: number;
	    silo_id: number;
	    name: string;
	    cohort_id?: number;
	    profession_id: number;
	    profession: string;
	    faction_id?: number;
	    home_floor: number;
	    tags: string[];
	    loyalty: number;
	    ambition: number;
	    ideologies: Record<string, number>;
	    influence: number;
	    action_points: number;
	    suspicion_level: number;
	    propaganda_level: number;
	    known_fragments: string[];
	    relations?: Record<string, number>;
	    leader_relations?: Record<string, number>;
	    beliefs?: FactBelief[];
	    is_representative: boolean;
	    alive: boolean;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Resident(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.silo_id = source["silo_id"];
	        this.name = source["name"];
	        this.cohort_id = source["cohort_id"];
	        this.profession_id = source["profession_id"];
	        this.profession = source["profession"];
	        this.faction_id = source["faction_id"];
	        this.home_floor = source["home_floor"];
	        this.tags = source["tags"];
	        this.loyalty = source["loyalty"];
	        this.ambition = source["ambition"];
	        this.ideologies = source["ideologies"];
	        this.influence = source["influence"];
	        this.action_points = source["action_points"];
	        this.suspicion_level = source["suspicion_level"];
	        this.propaganda_level = source["propaganda_level"];
	        this.known_fragments = source["known_fragments"];
	        this.relations = source["relations"];
	        this.leader_relations = source["leader_relations"];
	        this.beliefs = this.convertValues(source["beliefs"], FactBelief);
	        this.is_representative = source["is_representative"];
	        this.alive = source["alive"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class PopulationCohort {
	    id: number;
	    silo_id: number;
	    profession_id: number;
	    faction_id?: number;
	    name: string;
	    count: number;
	    ideology_profile: string[];
	    home_zone: string;
	    loyalty: number;
	    influence: number;
	    action_points: number;
	    panic_sensitivity: number;
	    ideologies: Record<string, number>;
	    known_fragments?: string[];
	    tags?: string[];
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new PopulationCohort(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.silo_id = source["silo_id"];
	        this.profession_id = source["profession_id"];
	        this.faction_id = source["faction_id"];
	        this.name = source["name"];
	        this.count = source["count"];
	        this.ideology_profile = source["ideology_profile"];
	        this.home_zone = source["home_zone"];
	        this.loyalty = source["loyalty"];
	        this.influence = source["influence"];
	        this.action_points = source["action_points"];
	        this.panic_sensitivity = source["panic_sensitivity"];
	        this.ideologies = source["ideologies"];
	        this.known_fragments = source["known_fragments"];
	        this.tags = source["tags"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class Floor {
	    id: number;
	    silo_id: number;
	    level: number;
	    function: string;
	    zone: string;
	    stability: number;
	    population: number;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Floor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.silo_id = source["silo_id"];
	        this.level = source["level"];
	        this.function = source["function"];
	        this.zone = source["zone"];
	        this.stability = source["stability"];
	        this.population = source["population"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class Relic {
	    id: number;
	    silo_id: number;
	    name: string;
	    description: string;
	    source_dept: string;
	    discovery_year: number;
	    effects: Record<string, number>;
	    location_tag?: string;
	    agent_id?: number;
	    profession_id?: number;
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Relic(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.silo_id = source["silo_id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.source_dept = source["source_dept"];
	        this.discovery_year = source["discovery_year"];
	        this.effects = source["effects"];
	        this.location_tag = source["location_tag"];
	        this.agent_id = source["agent_id"];
	        this.profession_id = source["profession_id"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class Profession {
	    id: number;
	    silo_id: number;
	    name: string;
	    class_type: string;
	    population: number;
	    ideologies: Record<string, number>;
	    panic_value: number;
	    productivity: number;
	    alertness: number;
	    power_level: number;
	    zone: string;
	    known_fragments: string[];
	    relations?: Record<string, number>;
	    beliefs?: FactBelief[];
	    action_points: number;
	    suspicion_level: number;
	    ambition: number;
	    influence: number;
	    propaganda_level: number;
	    player_imprint?: number;
	    channel_imprint?: number;
	    traits?: string[];
	    relics?: Relic[];
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Profession(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.silo_id = source["silo_id"];
	        this.name = source["name"];
	        this.class_type = source["class_type"];
	        this.population = source["population"];
	        this.ideologies = source["ideologies"];
	        this.panic_value = source["panic_value"];
	        this.productivity = source["productivity"];
	        this.alertness = source["alertness"];
	        this.power_level = source["power_level"];
	        this.zone = source["zone"];
	        this.known_fragments = source["known_fragments"];
	        this.relations = source["relations"];
	        this.beliefs = this.convertValues(source["beliefs"], FactBelief);
	        this.action_points = source["action_points"];
	        this.suspicion_level = source["suspicion_level"];
	        this.ambition = source["ambition"];
	        this.influence = source["influence"];
	        this.propaganda_level = source["propaganda_level"];
	        this.player_imprint = source["player_imprint"];
	        this.channel_imprint = source["channel_imprint"];
	        this.traits = source["traits"];
	        this.relics = this.convertValues(source["relics"], Relic);
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class Resource {
	    id: number;
	    silo_id: number;
	    type: string;
	    amount: number;
	    net_balance: number;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Resource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.silo_id = source["silo_id"];
	        this.type = source["type"];
	        this.amount = source["amount"];
	        this.net_balance = source["net_balance"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class EndingScoreShare {
	    player: number;
	    structural: number;
	    player_share: number;
	    structural_share: number;
	
	    static createFrom(source: any = {}) {
	        return new EndingScoreShare(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.player = source["player"];
	        this.structural = source["structural"];
	        this.player_share = source["player_share"];
	        this.structural_share = source["structural_share"];
	    }
	}
	export class EndingRecapEntry {
	    year: number;
	    month: number;
	    line?: string;
	    key: string;
	    title: string;
	    description?: string;
	    consequence?: string;
	
	    static createFrom(source: any = {}) {
	        return new EndingRecapEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.line = source["line"];
	        this.key = source["key"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.consequence = source["consequence"];
	    }
	}
	export class EndingExclusion {
	    reason_code: string;
	    params?: Record<string, any>;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new EndingExclusion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reason_code = source["reason_code"];
	        this.params = source["params"];
	        this.text = source["text"];
	    }
	}
	export class EndingEntityContribution {
	    entity_id: string;
	    kind: string;
	    name: string;
	    scores: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new EndingEntityContribution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entity_id = source["entity_id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.scores = source["scores"];
	    }
	}
	export class EndingDecision {
	    config_version: number;
	    selected: string;
	    minimum_score: number;
	    scores: Record<string, number>;
	    contributions: EndingEntityContribution[];
	    reason?: string;
	    pool?: string[];
	    excluded?: Record<string, string>;
	    excluded_details?: Record<string, EndingExclusion>;
	    explanations?: Record<string, string>;
	    recap?: EndingRecapEntry[];
	    pool_size?: number;
	    gate_gaps?: Record<string, string>;
	    score_share?: Record<string, EndingScoreShare>;
	    action_types?: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new EndingDecision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config_version = source["config_version"];
	        this.selected = source["selected"];
	        this.minimum_score = source["minimum_score"];
	        this.scores = source["scores"];
	        this.contributions = this.convertValues(source["contributions"], EndingEntityContribution);
	        this.reason = source["reason"];
	        this.pool = source["pool"];
	        this.excluded = source["excluded"];
	        this.excluded_details = this.convertValues(source["excluded_details"], EndingExclusion, true);
	        this.explanations = source["explanations"];
	        this.recap = this.convertValues(source["recap"], EndingRecapEntry);
	        this.pool_size = source["pool_size"];
	        this.gate_gaps = source["gate_gaps"];
	        this.score_share = this.convertValues(source["score_share"], EndingScoreShare, true);
	        this.action_types = source["action_types"];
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
	export class HistoryImpact {
	    id: number;
	    operation_id: number;
	    target_silo_id: number;
	    target_name: string;
	    action_id: string;
	    label: string;
	    year: number;
	    month: number;
	    legitimacy_delta: number;
	    cohesion_delta: number;
	    rebellion_delta: number;
	    pro_foreign_delta: number;
	    supplies_delta: number;
	    points: number;
	    summary: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryImpact(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.operation_id = source["operation_id"];
	        this.target_silo_id = source["target_silo_id"];
	        this.target_name = source["target_name"];
	        this.action_id = source["action_id"];
	        this.label = source["label"];
	        this.year = source["year"];
	        this.month = source["month"];
	        this.legitimacy_delta = source["legitimacy_delta"];
	        this.cohesion_delta = source["cohesion_delta"];
	        this.rebellion_delta = source["rebellion_delta"];
	        this.pro_foreign_delta = source["pro_foreign_delta"];
	        this.supplies_delta = source["supplies_delta"];
	        this.points = source["points"];
	        this.summary = source["summary"];
	    }
	}
	export class HistorySiloScore {
	    silo_id: number;
	    name: string;
	    points: number;
	    operation_count: number;
	    summary: string;
	    impacts?: HistoryImpact[];
	
	    static createFrom(source: any = {}) {
	        return new HistorySiloScore(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.silo_id = source["silo_id"];
	        this.name = source["name"];
	        this.points = source["points"];
	        this.operation_count = source["operation_count"];
	        this.summary = source["summary"];
	        this.impacts = this.convertValues(source["impacts"], HistoryImpact);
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
	export class HistoryInfluenceScore {
	    total: number;
	    grade: string;
	    summary: string;
	    silos: HistorySiloScore[];
	
	    static createFrom(source: any = {}) {
	        return new HistoryInfluenceScore(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.grade = source["grade"];
	        this.summary = source["summary"];
	        this.silos = this.convertValues(source["silos"], HistorySiloScore);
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
	export class GameScore {
	    total: number;
	    survival_points: number;
	    diversity_points: number;
	    heritage_points: number;
	    ideology_points: number;
	    multiplier: number;
	    history_influence?: HistoryInfluenceScore;
	
	    static createFrom(source: any = {}) {
	        return new GameScore(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.survival_points = source["survival_points"];
	        this.diversity_points = source["diversity_points"];
	        this.heritage_points = source["heritage_points"];
	        this.ideology_points = source["ideology_points"];
	        this.multiplier = source["multiplier"];
	        this.history_influence = this.convertValues(source["history_influence"], HistoryInfluenceScore);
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
	export class VictoryStatus {
	    is_won: boolean;
	    type: string;
	    description: string;
	    score?: GameScore;
	    decision?: EndingDecision;
	
	    static createFrom(source: any = {}) {
	        return new VictoryStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.is_won = source["is_won"];
	        this.type = source["type"];
	        this.description = source["description"];
	        this.score = this.convertValues(source["score"], GameScore);
	        this.decision = this.convertValues(source["decision"], EndingDecision);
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
	export class ItAuthorityState {
	    initialized: boolean;
	    r_op: number;
	    bailiff_loyalty: number;
	    bailiff_fear: number;
	    it_internal_loyalty: number;
	    it_internal_fear: number;
	    dispatch_count: number;
	    last_actions?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ItAuthorityState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.r_op = source["r_op"];
	        this.bailiff_loyalty = source["bailiff_loyalty"];
	        this.bailiff_fear = source["bailiff_fear"];
	        this.it_internal_loyalty = source["it_internal_loyalty"];
	        this.it_internal_fear = source["it_internal_fear"];
	        this.dispatch_count = source["dispatch_count"];
	        this.last_actions = source["last_actions"];
	    }
	}
	export class FactBelief {
	    fact_id: string;
	    b: number;
	    versions?: Record<string, number>;
	    observations?: string[];
	    obs_count: number;
	    permeation_counter?: number;
	    matured?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FactBelief(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fact_id = source["fact_id"];
	        this.b = source["b"];
	        this.versions = source["versions"];
	        this.observations = source["observations"];
	        this.obs_count = source["obs_count"];
	        this.permeation_counter = source["permeation_counter"];
	        this.matured = source["matured"];
	    }
	}
	export class PendingRequirement {
	    clause_id: string;
	    due_timestamp: number;
	    activated_year: number;
	    activated_month: number;
	
	    static createFrom(source: any = {}) {
	        return new PendingRequirement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.clause_id = source["clause_id"];
	        this.due_timestamp = source["due_timestamp"];
	        this.activated_year = source["activated_year"];
	        this.activated_month = source["activated_month"];
	    }
	}
	export class ProtocolDeviation {
	    clause_id: string;
	    kind: string;
	    severity: string;
	    year: number;
	    month: number;
	    open: boolean;
	    missed_count: number;
	    acknowledged: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProtocolDeviation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.clause_id = source["clause_id"];
	        this.kind = source["kind"];
	        this.severity = source["severity"];
	        this.year = source["year"];
	        this.month = source["month"];
	        this.open = source["open"];
	        this.missed_count = source["missed_count"];
	        this.acknowledged = source["acknowledged"];
	    }
	}
	export class ProtocolClause {
	    id: string;
	    version: number;
	    category: string;
	    description?: string;
	    forbidden_action?: string;
	    required_action?: string;
	    trigger_metric?: string;
	    trigger_at_least?: number;
	    deadline_months?: number;
	    target_metric?: string;
	    target_min?: number;
	    target_max?: number;
	    review_interval_months?: number;
	    severity: string;
	    intervention_points: number;
	    reporting_requirement?: string;
	    known_gaps?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProtocolClause(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.version = source["version"];
	        this.category = source["category"];
	        this.description = source["description"];
	        this.forbidden_action = source["forbidden_action"];
	        this.required_action = source["required_action"];
	        this.trigger_metric = source["trigger_metric"];
	        this.trigger_at_least = source["trigger_at_least"];
	        this.deadline_months = source["deadline_months"];
	        this.target_metric = source["target_metric"];
	        this.target_min = source["target_min"];
	        this.target_max = source["target_max"];
	        this.review_interval_months = source["review_interval_months"];
	        this.severity = source["severity"];
	        this.intervention_points = source["intervention_points"];
	        this.reporting_requirement = source["reporting_requirement"];
	        this.known_gaps = source["known_gaps"];
	    }
	}
	export class ProtocolState {
	    config_version: number;
	    believed_version: number;
	    believed_clauses?: ProtocolClause[];
	    deviations?: ProtocolDeviation[];
	    pending?: PendingRequirement[];
	    review_anchors?: Record<string, number>;
	    j: number;
	    warning_issued: boolean;
	    intervention_stage?: string;
	    stage_months: number;
	    failed_reviews: number;
	    g: number;
	    director_beliefs?: FactBelief[];
	    channel_open: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProtocolState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config_version = source["config_version"];
	        this.believed_version = source["believed_version"];
	        this.believed_clauses = this.convertValues(source["believed_clauses"], ProtocolClause);
	        this.deviations = this.convertValues(source["deviations"], ProtocolDeviation);
	        this.pending = this.convertValues(source["pending"], PendingRequirement);
	        this.review_anchors = source["review_anchors"];
	        this.j = source["j"];
	        this.warning_issued = source["warning_issued"];
	        this.intervention_stage = source["intervention_stage"];
	        this.stage_months = source["stage_months"];
	        this.failed_reviews = source["failed_reviews"];
	        this.g = source["g"];
	        this.director_beliefs = this.convertValues(source["director_beliefs"], FactBelief);
	        this.channel_open = source["channel_open"];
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
	export class PublicEvidenceRecord {
	    fact_id: string;
	    provenance: number;
	    coverage: number;
	    year: number;
	    month: number;
	
	    static createFrom(source: any = {}) {
	        return new PublicEvidenceRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fact_id = source["fact_id"];
	        this.provenance = source["provenance"];
	        this.coverage = source["coverage"];
	        this.year = source["year"];
	        this.month = source["month"];
	    }
	}
	export class PreFallIdeologySnapshot {
	    taken: boolean;
	    year?: number;
	    month?: number;
	    population: number;
	    ideologies?: Record<string, number>;
	    dominant_axis?: string;
	    open_qualified: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PreFallIdeologySnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.taken = source["taken"];
	        this.year = source["year"];
	        this.month = source["month"];
	        this.population = source["population"];
	        this.ideologies = source["ideologies"];
	        this.dominant_axis = source["dominant_axis"];
	        this.open_qualified = source["open_qualified"];
	    }
	}
	export class CountermeasureState {
	    relation_cooldown?: Record<string, number>;
	    contact_watch?: Record<string, number>;
	    location_lock_months?: number;
	    profession_lock_months?: number;
	    guarantee_eroded?: boolean;
	    identity_query_bound?: boolean;
	    archive_review_bound?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CountermeasureState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.relation_cooldown = source["relation_cooldown"];
	        this.contact_watch = source["contact_watch"];
	        this.location_lock_months = source["location_lock_months"];
	        this.profession_lock_months = source["profession_lock_months"];
	        this.guarantee_eroded = source["guarantee_eroded"];
	        this.identity_query_bound = source["identity_query_bound"];
	        this.archive_review_bound = source["archive_review_bound"];
	    }
	}
	export class EscapeResponseLogEntry {
	    year: number;
	    month: number;
	    decision: string;
	    weights?: Record<string, number>;
	    factors?: string;
	    outcome?: string;
	
	    static createFrom(source: any = {}) {
	        return new EscapeResponseLogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.decision = source["decision"];
	        this.weights = source["weights"];
	        this.factors = source["factors"];
	        this.outcome = source["outcome"];
	    }
	}
	export class EscapeResponseState {
	    initialized: boolean;
	    org_suspicion: number;
	    last_decision_year?: number;
	    last_decision_month?: number;
	    cover_active: boolean;
	    cover_months: number;
	    decisions?: EscapeResponseLogEntry[];
	
	    static createFrom(source: any = {}) {
	        return new EscapeResponseState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.org_suspicion = source["org_suspicion"];
	        this.last_decision_year = source["last_decision_year"];
	        this.last_decision_month = source["last_decision_month"];
	        this.cover_active = source["cover_active"];
	        this.cover_months = source["cover_months"];
	        this.decisions = this.convertValues(source["decisions"], EscapeResponseLogEntry);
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
	export class SpilloverDelivery {
	    kind: string;
	    target_silo: number;
	    year: number;
	    month: number;
	    arrive_year: number;
	    arrive_month: number;
	    quality: number;
	    delivered: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SpilloverDelivery(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.target_silo = source["target_silo"];
	        this.year = source["year"];
	        this.month = source["month"];
	        this.arrive_year = source["arrive_year"];
	        this.arrive_month = source["arrive_month"];
	        this.quality = source["quality"];
	        this.delivered = source["delivered"];
	    }
	}
	export class SpilloverChannel {
	    kind: string;
	    target_silo: number;
	    reliability: number;
	    exposure_cost: number;
	    year: number;
	    month: number;
	    uses?: number;
	    broken?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SpilloverChannel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.target_silo = source["target_silo"];
	        this.reliability = source["reliability"];
	        this.exposure_cost = source["exposure_cost"];
	        this.year = source["year"];
	        this.month = source["month"];
	        this.uses = source["uses"];
	        this.broken = source["broken"];
	    }
	}
	export class SpilloverPreparation {
	    channels?: SpilloverChannel[];
	    package_quality: number;
	    deliveries?: SpilloverDelivery[];
	
	    static createFrom(source: any = {}) {
	        return new SpilloverPreparation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.channels = this.convertValues(source["channels"], SpilloverChannel);
	        this.package_quality = source["package_quality"];
	        this.deliveries = this.convertValues(source["deliveries"], SpilloverDelivery);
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
	export class EscapePreparation {
	    initialized: boolean;
	    suits_functional: number;
	    supplies_packed: number;
	    materials_packed: number;
	    plan_completeness: number;
	    plan_roles?: string[];
	    drill_level: number;
	    care_ready: number;
	    production_start: boolean;
	    reception_stage?: string;
	    capacity?: number;
	    survivable_capacity?: number;
	    prep_exposure: number;
	
	    static createFrom(source: any = {}) {
	        return new EscapePreparation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.suits_functional = source["suits_functional"];
	        this.supplies_packed = source["supplies_packed"];
	        this.materials_packed = source["materials_packed"];
	        this.plan_completeness = source["plan_completeness"];
	        this.plan_roles = source["plan_roles"];
	        this.drill_level = source["drill_level"];
	        this.care_ready = source["care_ready"];
	        this.production_start = source["production_start"];
	        this.reception_stage = source["reception_stage"];
	        this.capacity = source["capacity"];
	        this.survivable_capacity = source["survivable_capacity"];
	        this.prep_exposure = source["prep_exposure"];
	    }
	}
	export class NegotiationLogEntry {
	    year: number;
	    month: number;
	    decider: string;
	    decision: string;
	    weights?: Record<string, number>;
	    factors?: string;
	    outcome?: string;
	
	    static createFrom(source: any = {}) {
	        return new NegotiationLogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.decider = source["decider"];
	        this.decision = source["decision"];
	        this.weights = source["weights"];
	        this.factors = source["factors"];
	        this.outcome = source["outcome"];
	    }
	}
	export class NegotiationState {
	    initialized: boolean;
	    channel_open: boolean;
	    opened_year?: number;
	    opened_month?: number;
	    mayor_disposition?: string;
	    rounds: number;
	    mayor_path?: string;
	    mayor_lean: number;
	    rebel_posture?: string;
	    stalled_rounds: number;
	    suppress_rounds: number;
	    offer_on_table: boolean;
	    offered_by?: string;
	    offer_terms?: string;
	    compromise_established: boolean;
	    compromise_year?: number;
	    compromise_month?: number;
	    takeover?: string;
	    closed: boolean;
	    close_reason?: string;
	    log?: NegotiationLogEntry[];
	
	    static createFrom(source: any = {}) {
	        return new NegotiationState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.channel_open = source["channel_open"];
	        this.opened_year = source["opened_year"];
	        this.opened_month = source["opened_month"];
	        this.mayor_disposition = source["mayor_disposition"];
	        this.rounds = source["rounds"];
	        this.mayor_path = source["mayor_path"];
	        this.mayor_lean = source["mayor_lean"];
	        this.rebel_posture = source["rebel_posture"];
	        this.stalled_rounds = source["stalled_rounds"];
	        this.suppress_rounds = source["suppress_rounds"];
	        this.offer_on_table = source["offer_on_table"];
	        this.offered_by = source["offered_by"];
	        this.offer_terms = source["offer_terms"];
	        this.compromise_established = source["compromise_established"];
	        this.compromise_year = source["compromise_year"];
	        this.compromise_month = source["compromise_month"];
	        this.takeover = source["takeover"];
	        this.closed = source["closed"];
	        this.close_reason = source["close_reason"];
	        this.log = this.convertValues(source["log"], NegotiationLogEntry);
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
	export class TopStanceState {
	    initialized: boolean;
	    mayor: string;
	    it: string;
	    guarantee: number;
	    reevaluations: number;
	
	    static createFrom(source: any = {}) {
	        return new TopStanceState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.mayor = source["mayor"];
	        this.it = source["it"];
	        this.guarantee = source["guarantee"];
	        this.reevaluations = source["reevaluations"];
	    }
	}
	export class OutsideState {
	    active: boolean;
	    supplies_left: number;
	    suit_integrity: number;
	    route_safety: number;
	    trapped_months: number;
	    tracking: string;
	    tracking_base: number;
	    elders: number;
	    wounded: number;
	    artisans: number;
	    leaders: number;
	    months_out: number;
	    demise_cause?: string;
	    attrition_freeze?: number;
	    attrition_starve?: number;
	    attrition_trap?: number;
	    attrition_pursuit?: number;
	
	    static createFrom(source: any = {}) {
	        return new OutsideState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.supplies_left = source["supplies_left"];
	        this.suit_integrity = source["suit_integrity"];
	        this.route_safety = source["route_safety"];
	        this.trapped_months = source["trapped_months"];
	        this.tracking = source["tracking"];
	        this.tracking_base = source["tracking_base"];
	        this.elders = source["elders"];
	        this.wounded = source["wounded"];
	        this.artisans = source["artisans"];
	        this.leaders = source["leaders"];
	        this.months_out = source["months_out"];
	        this.demise_cause = source["demise_cause"];
	        this.attrition_freeze = source["attrition_freeze"];
	        this.attrition_starve = source["attrition_starve"];
	        this.attrition_trap = source["attrition_trap"];
	        this.attrition_pursuit = source["attrition_pursuit"];
	    }
	}
	export class EscapeGroup {
	    initialized: boolean;
	    population: number;
	    departed?: number;
	    departed_year?: number;
	    departed_month?: number;
	    surviving: boolean;
	    fragile?: boolean;
	    evaluation_requested?: boolean;
	    outside: OutsideState;
	    carried_package?: number;
	
	    static createFrom(source: any = {}) {
	        return new EscapeGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.population = source["population"];
	        this.departed = source["departed"];
	        this.departed_year = source["departed_year"];
	        this.departed_month = source["departed_month"];
	        this.surviving = source["surviving"];
	        this.fragile = source["fragile"];
	        this.evaluation_requested = source["evaluation_requested"];
	        this.outside = this.convertValues(source["outside"], OutsideState);
	        this.carried_package = source["carried_package"];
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
	export class JudicialAttachment {
	    a_it: number;
	    a_mayor: number;
	    a_pact: number;
	    target_it: number;
	    target_mayor: number;
	    target_pact: number;
	    command_it: number;
	    command_mayor: number;
	    command_pact: number;
	    regime: string;
	    mayor_low_months: number;
	    mayor_high_months: number;
	    pact_low_months: number;
	    pact_qualified: boolean;
	    public_evidence_q: number;
	    independent_public_facts: number;
	    public_fact_keys?: string[];
	    pact_locked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new JudicialAttachment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.a_it = source["a_it"];
	        this.a_mayor = source["a_mayor"];
	        this.a_pact = source["a_pact"];
	        this.target_it = source["target_it"];
	        this.target_mayor = source["target_mayor"];
	        this.target_pact = source["target_pact"];
	        this.command_it = source["command_it"];
	        this.command_mayor = source["command_mayor"];
	        this.command_pact = source["command_pact"];
	        this.regime = source["regime"];
	        this.mayor_low_months = source["mayor_low_months"];
	        this.mayor_high_months = source["mayor_high_months"];
	        this.pact_low_months = source["pact_low_months"];
	        this.pact_qualified = source["pact_qualified"];
	        this.public_evidence_q = source["public_evidence_q"];
	        this.independent_public_facts = source["independent_public_facts"];
	        this.public_fact_keys = source["public_fact_keys"];
	        this.pact_locked = source["pact_locked"];
	    }
	}
	export class DecisiveShock {
	    value: number;
	    source: string;
	    year: number;
	    month: number;
	
	    static createFrom(source: any = {}) {
	        return new DecisiveShock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.source = source["source"];
	        this.year = source["year"];
	        this.month = source["month"];
	    }
	}
	export class ShadowAuthority {
	    initialized: boolean;
	    initialization_source: string;
	    w: number;
	    k: number;
	    e: number;
	    d: number;
	    p: number;
	    shocks?: number[];
	    decisive_shocks?: DecisiveShock[];
	    decisive_applied?: number;
	    police_obedience: number;
	    judicial: JudicialAttachment;
	
	    static createFrom(source: any = {}) {
	        return new ShadowAuthority(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.initialization_source = source["initialization_source"];
	        this.w = source["w"];
	        this.k = source["k"];
	        this.e = source["e"];
	        this.d = source["d"];
	        this.p = source["p"];
	        this.shocks = source["shocks"];
	        this.decisive_shocks = this.convertValues(source["decisive_shocks"], DecisiveShock);
	        this.decisive_applied = source["decisive_applied"];
	        this.police_obedience = source["police_obedience"];
	        this.judicial = this.convertValues(source["judicial"], JudicialAttachment);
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
	export class MayorOffice {
	    initialized: boolean;
	    holder_resident_id?: number;
	    holder_name: string;
	    legitimacy: number;
	
	    static createFrom(source: any = {}) {
	        return new MayorOffice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.holder_resident_id = source["holder_resident_id"];
	        this.holder_name = source["holder_name"];
	        this.legitimacy = source["legitimacy"];
	    }
	}
	export class BlindSpotDecisionLogEntry {
	    year: number;
	    month: number;
	    acted: boolean;
	    choice?: string;
	    channel?: string;
	    intensity?: number;
	    weights: string;
	    factors: string;
	
	    static createFrom(source: any = {}) {
	        return new BlindSpotDecisionLogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.acted = source["acted"];
	        this.choice = source["choice"];
	        this.channel = source["channel"];
	        this.intensity = source["intensity"];
	        this.weights = source["weights"];
	        this.factors = source["factors"];
	    }
	}
	export class BlindSpotEvidenceEntry {
	    year: number;
	    month: number;
	    source: string;
	    magnitude: number;
	    seq: number;
	
	    static createFrom(source: any = {}) {
	        return new BlindSpotEvidenceEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.source = source["source"];
	        this.magnitude = source["magnitude"];
	        this.seq = source["seq"];
	    }
	}
	export class BlindSpotTraceEntry {
	    year: number;
	    month: number;
	    channel: string;
	    kind: string;
	    magnitude: number;
	    seq: number;
	
	    static createFrom(source: any = {}) {
	        return new BlindSpotTraceEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.channel = source["channel"];
	        this.kind = source["kind"];
	        this.magnitude = source["magnitude"];
	        this.seq = source["seq"];
	    }
	}
	export class BlindSpotCultivationState {
	    initialized?: boolean;
	    coverage: number[];
	    bias: number[];
	    suspicion: number;
	    stage?: string;
	    stage_months?: number;
	    traces?: BlindSpotTraceEntry[];
	    trace_seq?: number;
	    evidence?: BlindSpotEvidenceEntry[];
	    channel_reset_month: number[];
	    strict_until?: number;
	    active_disguise?: string;
	    log?: BlindSpotDecisionLogEntry[];
	
	    static createFrom(source: any = {}) {
	        return new BlindSpotCultivationState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.coverage = source["coverage"];
	        this.bias = source["bias"];
	        this.suspicion = source["suspicion"];
	        this.stage = source["stage"];
	        this.stage_months = source["stage_months"];
	        this.traces = this.convertValues(source["traces"], BlindSpotTraceEntry);
	        this.trace_seq = source["trace_seq"];
	        this.evidence = this.convertValues(source["evidence"], BlindSpotEvidenceEntry);
	        this.channel_reset_month = source["channel_reset_month"];
	        this.strict_until = source["strict_until"];
	        this.active_disguise = source["active_disguise"];
	        this.log = this.convertValues(source["log"], BlindSpotDecisionLogEntry);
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
	export class BlackBoxLogEntry {
	    year: number;
	    month: number;
	    theta_hat: number;
	    lo: number;
	    hi: number;
	    p_danger: number;
	    chosen_r: number;
	    utility: number;
	    reason?: string;
	    factors: string;
	
	    static createFrom(source: any = {}) {
	        return new BlackBoxLogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.theta_hat = source["theta_hat"];
	        this.lo = source["lo"];
	        this.hi = source["hi"];
	        this.p_danger = source["p_danger"];
	        this.chosen_r = source["chosen_r"];
	        this.utility = source["utility"];
	        this.reason = source["reason"];
	        this.factors = source["factors"];
	    }
	}
	export class BlackBoxPendingObservation {
	    arrive_year: number;
	    arrive_month: number;
	    reflected_year: number;
	    reflected_month: number;
	    signal_type: string;
	    value: number;
	    seq: number;
	
	    static createFrom(source: any = {}) {
	        return new BlackBoxPendingObservation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.arrive_year = source["arrive_year"];
	        this.arrive_month = source["arrive_month"];
	        this.reflected_year = source["reflected_year"];
	        this.reflected_month = source["reflected_month"];
	        this.signal_type = source["signal_type"];
	        this.value = source["value"];
	        this.seq = source["seq"];
	    }
	}
	export class Silo1BlackBoxState {
	    initialized?: boolean;
	    theta: number;
	    disguise_tempo?: number;
	    disguise_posture?: number[];
	    report_style?: number[];
	    belief?: number[];
	    last_assigned_risk: number;
	    current_execution: number;
	    pending_observations?: BlackBoxPendingObservation[];
	    obs_seq?: number;
	    probe_cooldown?: number;
	    obedience_pulse?: number;
	    log?: BlackBoxLogEntry[];
	
	    static createFrom(source: any = {}) {
	        return new Silo1BlackBoxState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.theta = source["theta"];
	        this.disguise_tempo = source["disguise_tempo"];
	        this.disguise_posture = source["disguise_posture"];
	        this.report_style = source["report_style"];
	        this.belief = source["belief"];
	        this.last_assigned_risk = source["last_assigned_risk"];
	        this.current_execution = source["current_execution"];
	        this.pending_observations = this.convertValues(source["pending_observations"], BlackBoxPendingObservation);
	        this.obs_seq = source["obs_seq"];
	        this.probe_cooldown = source["probe_cooldown"];
	        this.obedience_pulse = source["obedience_pulse"];
	        this.log = this.convertValues(source["log"], BlackBoxLogEntry);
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
	export class Silo {
	    id: number;
	    world_id: number;
	    name: string;
	    traits: string[];
	    archetype?: string;
	    safeguard_risk: number;
	    black_box: Silo1BlackBoxState;
	    blind_spot: BlindSpotCultivationState;
	    safeguard_incidents?: Record<string, number>;
	    total_population: number;
	    legitimacy: number;
	    mayor: MayorOffice;
	    authority: ShadowAuthority;
	    escaped_group: EscapeGroup;
	    top_stance: TopStanceState;
	    negotiation: NegotiationState;
	    escape_prep: EscapePreparation;
	    spillover_prep: SpilloverPreparation;
	    escape_response: EscapeResponseState;
	    countermeasure: CountermeasureState;
	    pre_fall_snapshot: PreFallIdeologySnapshot;
	    public_order_vacuum?: boolean;
	    public_evidence?: PublicEvidenceRecord[];
	    verified_evidence?: string[];
	    protocol: ProtocolState;
	    it_authority: ItAuthorityState;
	    cohesion: number;
	    rebellion: number;
	    dept_tension: number;
	    history_burden: number;
	    event_trigger: number;
	    current_year: number;
	    current_month: number;
	    silo1_destroyed: boolean;
	    victory_status?: VictoryStatus;
	    resources: Resource[];
	    professions: Profession[];
	    floors: Floor[];
	    cohorts?: PopulationCohort[];
	    residents?: Resident[];
	    factions?: Faction[];
	    relics?: Relic[];
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Silo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.world_id = source["world_id"];
	        this.name = source["name"];
	        this.traits = source["traits"];
	        this.archetype = source["archetype"];
	        this.safeguard_risk = source["safeguard_risk"];
	        this.black_box = this.convertValues(source["black_box"], Silo1BlackBoxState);
	        this.blind_spot = this.convertValues(source["blind_spot"], BlindSpotCultivationState);
	        this.safeguard_incidents = source["safeguard_incidents"];
	        this.total_population = source["total_population"];
	        this.legitimacy = source["legitimacy"];
	        this.mayor = this.convertValues(source["mayor"], MayorOffice);
	        this.authority = this.convertValues(source["authority"], ShadowAuthority);
	        this.escaped_group = this.convertValues(source["escaped_group"], EscapeGroup);
	        this.top_stance = this.convertValues(source["top_stance"], TopStanceState);
	        this.negotiation = this.convertValues(source["negotiation"], NegotiationState);
	        this.escape_prep = this.convertValues(source["escape_prep"], EscapePreparation);
	        this.spillover_prep = this.convertValues(source["spillover_prep"], SpilloverPreparation);
	        this.escape_response = this.convertValues(source["escape_response"], EscapeResponseState);
	        this.countermeasure = this.convertValues(source["countermeasure"], CountermeasureState);
	        this.pre_fall_snapshot = this.convertValues(source["pre_fall_snapshot"], PreFallIdeologySnapshot);
	        this.public_order_vacuum = source["public_order_vacuum"];
	        this.public_evidence = this.convertValues(source["public_evidence"], PublicEvidenceRecord);
	        this.verified_evidence = source["verified_evidence"];
	        this.protocol = this.convertValues(source["protocol"], ProtocolState);
	        this.it_authority = this.convertValues(source["it_authority"], ItAuthorityState);
	        this.cohesion = source["cohesion"];
	        this.rebellion = source["rebellion"];
	        this.dept_tension = source["dept_tension"];
	        this.history_burden = source["history_burden"];
	        this.event_trigger = source["event_trigger"];
	        this.current_year = source["current_year"];
	        this.current_month = source["current_month"];
	        this.silo1_destroyed = source["silo1_destroyed"];
	        this.victory_status = this.convertValues(source["victory_status"], VictoryStatus);
	        this.resources = this.convertValues(source["resources"], Resource);
	        this.professions = this.convertValues(source["professions"], Profession);
	        this.floors = this.convertValues(source["floors"], Floor);
	        this.cohorts = this.convertValues(source["cohorts"], PopulationCohort);
	        this.residents = this.convertValues(source["residents"], Resident);
	        this.factions = this.convertValues(source["factions"], Faction);
	        this.relics = this.convertValues(source["relics"], Relic);
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class ActionOutcome {
	    silo: Silo;
	    agent: Agent;
	    agent_stats: AgentStats;
	    available_actions?: PlayerActionMeta[];
	    world?: WorldView;
	    result: ActionResult;
	    logs: string[];
	    stories: StoryEvent[];
	    game_over: boolean;
	    ending_narrative?: string;
	
	    static createFrom(source: any = {}) {
	        return new ActionOutcome(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.silo = this.convertValues(source["silo"], Silo);
	        this.agent = this.convertValues(source["agent"], Agent);
	        this.agent_stats = this.convertValues(source["agent_stats"], AgentStats);
	        this.available_actions = this.convertValues(source["available_actions"], PlayerActionMeta);
	        this.world = this.convertValues(source["world"], WorldView);
	        this.result = this.convertValues(source["result"], ActionResult);
	        this.logs = source["logs"];
	        this.stories = this.convertValues(source["stories"], StoryEvent);
	        this.game_over = source["game_over"];
	        this.ending_narrative = source["ending_narrative"];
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
	
	export class AgendaOption {
	    action_id: string;
	    action_type: string;
	    label: string;
	    preset_target?: string;
	    preset_fragments?: string[];
	    expected_effect?: string;
	    known_risk?: string;
	    enabled: boolean;
	    disabled_reason?: string;
	    ap_cost: number;
	    duration_months: number;
	    success_rate?: number;
	
	    static createFrom(source: any = {}) {
	        return new AgendaOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action_id = source["action_id"];
	        this.action_type = source["action_type"];
	        this.label = source["label"];
	        this.preset_target = source["preset_target"];
	        this.preset_fragments = source["preset_fragments"];
	        this.expected_effect = source["expected_effect"];
	        this.known_risk = source["known_risk"];
	        this.enabled = source["enabled"];
	        this.disabled_reason = source["disabled_reason"];
	        this.ap_cost = source["ap_cost"];
	        this.duration_months = source["duration_months"];
	        this.success_rate = source["success_rate"];
	    }
	}
	export class AgendaCard {
	    id: string;
	    kicker: string;
	    title: string;
	    note: string;
	    severity: string;
	    deadline_year?: number;
	    deadline_month?: number;
	    deadline_note?: string;
	    revision: string;
	    changed: boolean;
	    options: AgendaOption[];
	
	    static createFrom(source: any = {}) {
	        return new AgendaCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kicker = source["kicker"];
	        this.title = source["title"];
	        this.note = source["note"];
	        this.severity = source["severity"];
	        this.deadline_year = source["deadline_year"];
	        this.deadline_month = source["deadline_month"];
	        this.deadline_note = source["deadline_note"];
	        this.revision = source["revision"];
	        this.changed = source["changed"];
	        this.options = this.convertValues(source["options"], AgendaOption);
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
	
	export class EndingHorizon {
	    ending_horizon_year?: number;
	    ending_horizon_month?: number;
	    months_to_horizon: number;
	    ending_horizon_source: string;
	    ending_horizon_label?: string;
	    ending_horizon_estimated: boolean;
	    ending_horizon_confidence: string;
	    ending_horizon_overdue?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EndingHorizon(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ending_horizon_year = source["ending_horizon_year"];
	        this.ending_horizon_month = source["ending_horizon_month"];
	        this.months_to_horizon = source["months_to_horizon"];
	        this.ending_horizon_source = source["ending_horizon_source"];
	        this.ending_horizon_label = source["ending_horizon_label"];
	        this.ending_horizon_estimated = source["ending_horizon_estimated"];
	        this.ending_horizon_confidence = source["ending_horizon_confidence"];
	        this.ending_horizon_overdue = source["ending_horizon_overdue"];
	    }
	}
	export class PlayerFactDetail {
	    fact_id: string;
	    display_title: string;
	    b: number;
	    shareable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PlayerFactDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fact_id = source["fact_id"];
	        this.display_title = source["display_title"];
	        this.b = source["b"];
	        this.shareable = source["shareable"];
	    }
	}
	export class DirectiveBudgetView {
	    limit: number;
	    used: number;
	    remaining: number;
	    enforced: boolean;
	    month_key?: string;
	    departments?: string[];
	
	    static createFrom(source: any = {}) {
	        return new DirectiveBudgetView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.limit = source["limit"];
	        this.used = source["used"];
	        this.remaining = source["remaining"];
	        this.enforced = source["enforced"];
	        this.month_key = source["month_key"];
	        this.departments = source["departments"];
	    }
	}
	export class AgendaView {
	    year: number;
	    month: number;
	    cards: AgendaCard[];
	    directive_budget: DirectiveBudgetView;
	    success_rate_available: boolean;
	    success_rate_note: string;
	    revision: string;
	    month_key: string;
	    changed_since_last_view: boolean;
	    changed_this_month: boolean;
	    changed_card_ids?: string[];
	    shareable_fact_count: number;
	    shareable_facts?: PlayerFactDetail[];
	    ending_horizon?: EndingHorizon;
	
	    static createFrom(source: any = {}) {
	        return new AgendaView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.cards = this.convertValues(source["cards"], AgendaCard);
	        this.directive_budget = this.convertValues(source["directive_budget"], DirectiveBudgetView);
	        this.success_rate_available = source["success_rate_available"];
	        this.success_rate_note = source["success_rate_note"];
	        this.revision = source["revision"];
	        this.month_key = source["month_key"];
	        this.changed_since_last_view = source["changed_since_last_view"];
	        this.changed_this_month = source["changed_this_month"];
	        this.changed_card_ids = source["changed_card_ids"];
	        this.shareable_fact_count = source["shareable_fact_count"];
	        this.shareable_facts = this.convertValues(source["shareable_facts"], PlayerFactDetail);
	        this.ending_horizon = this.convertValues(source["ending_horizon"], EndingHorizon);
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
	
	export class AgentAction {
	    type: string;
	    action_id?: string;
	    target_dept?: string;
	    fragment_ids?: string[];
	    profession_action?: string;
	    resource_target?: string;
	    target_faction_id?: number;
	    cost: number;
	
	    static createFrom(source: any = {}) {
	        return new AgentAction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.action_id = source["action_id"];
	        this.target_dept = source["target_dept"];
	        this.fragment_ids = source["fragment_ids"];
	        this.profession_action = source["profession_action"];
	        this.resource_target = source["resource_target"];
	        this.target_faction_id = source["target_faction_id"];
	        this.cost = source["cost"];
	    }
	}
	
	
	
	
	
	
	
	
	
	export class NeighborSiloConfig {
	    name: string;
	    agent_name: string;
	    profession: string;
	
	    static createFrom(source: any = {}) {
	        return new NeighborSiloConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.agent_name = source["agent_name"];
	        this.profession = source["profession"];
	    }
	}
	export class CreateGameRequest {
	    silo_name: string;
	    start_year: number;
	    trait_ids: string[];
	    agent_name: string;
	    profession: string;
	    seed?: number;
	    archetype?: string;
	    pacing?: WorldPacing;
	    neighbor?: NeighborSiloConfig;
	    include_silo1?: boolean;
	    silo1_black_box?: boolean;
	    enforce_directive_budget?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CreateGameRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.silo_name = source["silo_name"];
	        this.start_year = source["start_year"];
	        this.trait_ids = source["trait_ids"];
	        this.agent_name = source["agent_name"];
	        this.profession = source["profession"];
	        this.seed = source["seed"];
	        this.archetype = source["archetype"];
	        this.pacing = this.convertValues(source["pacing"], WorldPacing);
	        this.neighbor = this.convertValues(source["neighbor"], NeighborSiloConfig);
	        this.include_silo1 = source["include_silo1"];
	        this.silo1_black_box = source["silo1_black_box"];
	        this.enforce_directive_budget = source["enforce_directive_budget"];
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
	
	export class DepartmentFactDetail {
	    fact_id: string;
	    kind: string;
	    display_title: string;
	    title?: string;
	    b: number;
	    matured: boolean;
	    shareable: boolean;
	    permeating: boolean;
	    months_left: number;
	    leak?: boolean;
	    faction?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DepartmentFactDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fact_id = source["fact_id"];
	        this.kind = source["kind"];
	        this.display_title = source["display_title"];
	        this.title = source["title"];
	        this.b = source["b"];
	        this.matured = source["matured"];
	        this.shareable = source["shareable"];
	        this.permeating = source["permeating"];
	        this.months_left = source["months_left"];
	        this.leak = source["leak"];
	        this.faction = source["faction"];
	    }
	}
	export class PermeationProgress {
	    fact_id: string;
	    months_left: number;
	    belief: number;
	
	    static createFrom(source: any = {}) {
	        return new PermeationProgress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fact_id = source["fact_id"];
	        this.months_left = source["months_left"];
	        this.belief = source["belief"];
	    }
	}
	export class DepartmentFactCoverage {
	    name: string;
	    above_floor: number;
	    matured: number;
	    permeating?: PermeationProgress[];
	    facts?: DepartmentFactDetail[];
	
	    static createFrom(source: any = {}) {
	        return new DepartmentFactCoverage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.above_floor = source["above_floor"];
	        this.matured = source["matured"];
	        this.permeating = this.convertValues(source["permeating"], PermeationProgress);
	        this.facts = this.convertValues(source["facts"], DepartmentFactDetail);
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
	
	
	
	
	
	
	
	
	
	
	
	
	export class StoryEventLog {
	    id: number;
	    silo_id: number;
	    timestamp: number;
	    year: number;
	    month: number;
	    source: string;
	    event_id: string;
	    category: string;
	    title: string;
	    description: string;
	    type: string;
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new StoryEventLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.silo_id = source["silo_id"];
	        this.timestamp = source["timestamp"];
	        this.year = source["year"];
	        this.month = source["month"];
	        this.source = source["source"];
	        this.event_id = source["event_id"];
	        this.category = source["category"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.type = source["type"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class EventHistoryResult {
	    events: StoryEventLog[];
	    next_before_event_id?: number;
	    has_more: boolean;
	    before_event_id?: number;
	
	    static createFrom(source: any = {}) {
	        return new EventHistoryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.events = this.convertValues(source["events"], StoryEventLog);
	        this.next_before_event_id = source["next_before_event_id"];
	        this.has_more = source["has_more"];
	        this.before_event_id = source["before_event_id"];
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
	export class WitnessChoice {
	    id: string;
	    title: string;
	    lit: boolean;
	    locked?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WitnessChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.lit = source["lit"];
	        this.locked = source["locked"];
	    }
	}
	export class WitnessNode {
	    id: string;
	    title: string;
	    lit: boolean;
	    locked?: boolean;
	    reserved?: boolean;
	    count?: number;
	    lock_note?: string;
	    missing?: string[];
	    guide?: string;
	    note?: string;
	    choices?: WitnessChoice[];
	
	    static createFrom(source: any = {}) {
	        return new WitnessNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.lit = source["lit"];
	        this.locked = source["locked"];
	        this.reserved = source["reserved"];
	        this.count = source["count"];
	        this.lock_note = source["lock_note"];
	        this.missing = source["missing"];
	        this.guide = source["guide"];
	        this.note = source["note"];
	        this.choices = this.convertValues(source["choices"], WitnessChoice);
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
	export class WitnessBranch {
	    branch: string;
	    title: string;
	    note?: string;
	    nodes: WitnessNode[];
	
	    static createFrom(source: any = {}) {
	        return new WitnessBranch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.branch = source["branch"];
	        this.title = source["title"];
	        this.note = source["note"];
	        this.nodes = this.convertValues(source["nodes"], WitnessNode);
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
	export class WitnessTree {
	    branches: WitnessBranch[];
	    shadow?: string;
	
	    static createFrom(source: any = {}) {
	        return new WitnessTree(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.branches = this.convertValues(source["branches"], WitnessBranch);
	        this.shadow = source["shadow"];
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
	export class OmenFact {
	    key: string;
	    title: string;
	    count?: number;
	    year?: number;
	    month?: number;
	
	    static createFrom(source: any = {}) {
	        return new OmenFact(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.title = source["title"];
	        this.count = source["count"];
	        this.year = source["year"];
	        this.month = source["month"];
	    }
	}
	export class LineShift {
	    year: number;
	    month: number;
	    from?: string;
	    to: string;
	
	    static createFrom(source: any = {}) {
	        return new LineShift(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.from = source["from"];
	        this.to = source["to"];
	    }
	}
	export class LineMilestone {
	    key: string;
	    title: string;
	    lit: boolean;
	    count?: number;
	
	    static createFrom(source: any = {}) {
	        return new LineMilestone(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.title = source["title"];
	        this.lit = source["lit"];
	        this.count = source["count"];
	    }
	}
	export class LineProgress {
	    line: string;
	    title: string;
	    depth: number;
	    last_advanced?: number;
	    qualified: boolean;
	    qual_note?: string;
	    regressed?: boolean;
	    closed?: boolean;
	    close_note?: string;
	    milestones: LineMilestone[];
	
	    static createFrom(source: any = {}) {
	        return new LineProgress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.line = source["line"];
	        this.title = source["title"];
	        this.depth = source["depth"];
	        this.last_advanced = source["last_advanced"];
	        this.qualified = source["qualified"];
	        this.qual_note = source["qual_note"];
	        this.regressed = source["regressed"];
	        this.closed = source["closed"];
	        this.close_note = source["close_note"];
	        this.milestones = this.convertValues(source["milestones"], LineMilestone);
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
	export class LinesProgress {
	    main_line?: string;
	    lines: LineProgress[];
	    shifts?: LineShift[];
	    omens?: OmenFact[];
	
	    static createFrom(source: any = {}) {
	        return new LinesProgress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.main_line = source["main_line"];
	        this.lines = this.convertValues(source["lines"], LineProgress);
	        this.shifts = this.convertValues(source["shifts"], LineShift);
	        this.omens = this.convertValues(source["omens"], OmenFact);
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
	export class ResidentFactAcceptance {
	    fact_id: string;
	    published: boolean;
	    holders: number;
	    accepted: number;
	    total: number;
	    share: number;
	    required_count: number;
	    qualifies: boolean;
	    months_left: number;
	    unheard: number;
	    at_risk: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ResidentFactAcceptance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fact_id = source["fact_id"];
	        this.published = source["published"];
	        this.holders = source["holders"];
	        this.accepted = source["accepted"];
	        this.total = source["total"];
	        this.share = source["share"];
	        this.required_count = source["required_count"];
	        this.qualifies = source["qualifies"];
	        this.months_left = source["months_left"];
	        this.unheard = source["unheard"];
	        this.at_risk = source["at_risk"];
	    }
	}
	export class ResidentAcceptanceProgress {
	    total_residents: number;
	    required_share: number;
	    required_facts: number;
	    accepted_facts: number;
	    missing_facts: number;
	    gate_open: boolean;
	    facts: ResidentFactAcceptance[];
	    warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new ResidentAcceptanceProgress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total_residents = source["total_residents"];
	        this.required_share = source["required_share"];
	        this.required_facts = source["required_facts"];
	        this.accepted_facts = source["accepted_facts"];
	        this.missing_facts = source["missing_facts"];
	        this.gate_open = source["gate_open"];
	        this.facts = this.convertValues(source["facts"], ResidentFactAcceptance);
	        this.warning = source["warning"];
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
	export class InformationChainNode {
	    key: string;
	    title: string;
	    lit: boolean;
	    count?: number;
	
	    static createFrom(source: any = {}) {
	        return new InformationChainNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.title = source["title"];
	        this.lit = source["lit"];
	        this.count = source["count"];
	    }
	}
	export class InformationProgress {
	    nodes: InformationChainNode[];
	    departments: DepartmentFactCoverage[];
	    gate_fact_count: number;
	    belief_floor: number;
	    permeation_months: number;
	    reset_omen_seen: boolean;
	    reset_countermeasure_done: boolean;
	    reset_countermeasure_shares: number;
	    reset_countermeasure_required: number;
	    reset_execution_pending: boolean;
	    reset_execution_months_left: number;
	    resident: ResidentAcceptanceProgress;
	    player_facts: PlayerFactDetail[];
	    shareable_fact_count: number;
	
	    static createFrom(source: any = {}) {
	        return new InformationProgress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodes = this.convertValues(source["nodes"], InformationChainNode);
	        this.departments = this.convertValues(source["departments"], DepartmentFactCoverage);
	        this.gate_fact_count = source["gate_fact_count"];
	        this.belief_floor = source["belief_floor"];
	        this.permeation_months = source["permeation_months"];
	        this.reset_omen_seen = source["reset_omen_seen"];
	        this.reset_countermeasure_done = source["reset_countermeasure_done"];
	        this.reset_countermeasure_shares = source["reset_countermeasure_shares"];
	        this.reset_countermeasure_required = source["reset_countermeasure_required"];
	        this.reset_execution_pending = source["reset_execution_pending"];
	        this.reset_execution_months_left = source["reset_execution_months_left"];
	        this.resident = this.convertValues(source["resident"], ResidentAcceptanceProgress);
	        this.player_facts = this.convertValues(source["player_facts"], PlayerFactDetail);
	        this.shareable_fact_count = source["shareable_fact_count"];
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
	export class EventQueueState {
	    silo: Silo;
	    agent: Agent;
	    agent_stats: AgentStats;
	    available_actions?: PlayerActionMeta[];
	    world?: WorldView;
	    game_over: boolean;
	    ending_narrative?: string;
	    pending_events: number;
	    pending_operation?: string;
	    information_progress?: InformationProgress;
	    lines_progress?: LinesProgress;
	    witness_tree?: WitnessTree;
	
	    static createFrom(source: any = {}) {
	        return new EventQueueState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.silo = this.convertValues(source["silo"], Silo);
	        this.agent = this.convertValues(source["agent"], Agent);
	        this.agent_stats = this.convertValues(source["agent_stats"], AgentStats);
	        this.available_actions = this.convertValues(source["available_actions"], PlayerActionMeta);
	        this.world = this.convertValues(source["world"], WorldView);
	        this.game_over = source["game_over"];
	        this.ending_narrative = source["ending_narrative"];
	        this.pending_events = source["pending_events"];
	        this.pending_operation = source["pending_operation"];
	        this.information_progress = this.convertValues(source["information_progress"], InformationProgress);
	        this.lines_progress = this.convertValues(source["lines_progress"], LinesProgress);
	        this.witness_tree = this.convertValues(source["witness_tree"], WitnessTree);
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
	export class EventStepResult {
	    silo: Silo;
	    agent: Agent;
	    agent_stats: AgentStats;
	    available_actions?: PlayerActionMeta[];
	    world?: WorldView;
	    game_over: boolean;
	    ending_narrative?: string;
	    pending_events: number;
	    pending_operation?: string;
	    processed_event_id?: string;
	    processed_event_type?: string;
	    operation_complete: boolean;
	    logs?: string[];
	    stories?: StoryEvent[];
	    action_result?: ActionResult;
	    information_progress?: InformationProgress;
	    lines_progress?: LinesProgress;
	    witness_tree?: WitnessTree;
	
	    static createFrom(source: any = {}) {
	        return new EventStepResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.silo = this.convertValues(source["silo"], Silo);
	        this.agent = this.convertValues(source["agent"], Agent);
	        this.agent_stats = this.convertValues(source["agent_stats"], AgentStats);
	        this.available_actions = this.convertValues(source["available_actions"], PlayerActionMeta);
	        this.world = this.convertValues(source["world"], WorldView);
	        this.game_over = source["game_over"];
	        this.ending_narrative = source["ending_narrative"];
	        this.pending_events = source["pending_events"];
	        this.pending_operation = source["pending_operation"];
	        this.processed_event_id = source["processed_event_id"];
	        this.processed_event_type = source["processed_event_type"];
	        this.operation_complete = source["operation_complete"];
	        this.logs = source["logs"];
	        this.stories = this.convertValues(source["stories"], StoryEvent);
	        this.action_result = this.convertValues(source["action_result"], ActionResult);
	        this.information_progress = this.convertValues(source["information_progress"], InformationProgress);
	        this.lines_progress = this.convertValues(source["lines_progress"], LinesProgress);
	        this.witness_tree = this.convertValues(source["witness_tree"], WitnessTree);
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
	
	
	
	export class FragmentTemplateMeta {
	    id: string;
	    title: string;
	    department: string;
	    tier: string;
	    theme: string;
	    document_form: string;
	    body_template: string;
	    locked_claims: string[];
	    next_leads: string;
	
	    static createFrom(source: any = {}) {
	        return new FragmentTemplateMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.department = source["department"];
	        this.tier = source["tier"];
	        this.theme = source["theme"];
	        this.document_form = source["document_form"];
	        this.body_template = source["body_template"];
	        this.locked_claims = source["locked_claims"];
	        this.next_leads = source["next_leads"];
	    }
	}
	
	export class ProfessionActionMeta {
	    id: string;
	    profession: string;
	    label: string;
	    description: string;
	    ap_cost: number;
	    target_type: string;
	    suspicion_penalty: number;
	
	    static createFrom(source: any = {}) {
	        return new ProfessionActionMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.profession = source["profession"];
	        this.label = source["label"];
	        this.description = source["description"];
	        this.ap_cost = source["ap_cost"];
	        this.target_type = source["target_type"];
	        this.suspicion_penalty = source["suspicion_penalty"];
	    }
	}
	export class GameState {
	    silo: Silo;
	    agent: Agent;
	    agent_stats: AgentStats;
	    game_over: boolean;
	    ending_narrative?: string;
	    victory_status?: VictoryStatus;
	    profession_actions?: ProfessionActionMeta[];
	    available_actions?: PlayerActionMeta[];
	    world?: WorldView;
	    information_progress?: InformationProgress;
	    lines_progress?: LinesProgress;
	    witness_tree?: WitnessTree;
	    directive_budget?: DirectiveBudgetView;
	    ending_horizon?: EndingHorizon;
	
	    static createFrom(source: any = {}) {
	        return new GameState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.silo = this.convertValues(source["silo"], Silo);
	        this.agent = this.convertValues(source["agent"], Agent);
	        this.agent_stats = this.convertValues(source["agent_stats"], AgentStats);
	        this.game_over = source["game_over"];
	        this.ending_narrative = source["ending_narrative"];
	        this.victory_status = this.convertValues(source["victory_status"], VictoryStatus);
	        this.profession_actions = this.convertValues(source["profession_actions"], ProfessionActionMeta);
	        this.available_actions = this.convertValues(source["available_actions"], PlayerActionMeta);
	        this.world = this.convertValues(source["world"], WorldView);
	        this.information_progress = this.convertValues(source["information_progress"], InformationProgress);
	        this.lines_progress = this.convertValues(source["lines_progress"], LinesProgress);
	        this.witness_tree = this.convertValues(source["witness_tree"], WitnessTree);
	        this.directive_budget = this.convertValues(source["directive_budget"], DirectiveBudgetView);
	        this.ending_horizon = this.convertValues(source["ending_horizon"], EndingHorizon);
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
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	export class PendingConsequence {
	    id: string;
	    kind: string;
	    title: string;
	    source_action?: string;
	    source_event_id?: string;
	    status: string;
	    due_year?: number;
	    due_month?: number;
	    remaining_months: number;
	    rewritten: boolean;
	    rewritten_by?: string;
	    applied_year?: number;
	    applied_month?: number;
	    description?: string;
	    resolution?: string;
	    effects_known: boolean;
	    expected_effects?: string[];
	    target_silo_id?: number;
	
	    static createFrom(source: any = {}) {
	        return new PendingConsequence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.title = source["title"];
	        this.source_action = source["source_action"];
	        this.source_event_id = source["source_event_id"];
	        this.status = source["status"];
	        this.due_year = source["due_year"];
	        this.due_month = source["due_month"];
	        this.remaining_months = source["remaining_months"];
	        this.rewritten = source["rewritten"];
	        this.rewritten_by = source["rewritten_by"];
	        this.applied_year = source["applied_year"];
	        this.applied_month = source["applied_month"];
	        this.description = source["description"];
	        this.resolution = source["resolution"];
	        this.effects_known = source["effects_known"];
	        this.expected_effects = source["expected_effects"];
	        this.target_silo_id = source["target_silo_id"];
	    }
	}
	export class PendingConsequenceFilter {
	    include_resolved?: boolean;
	    since_year?: number;
	    since_month?: number;
	
	    static createFrom(source: any = {}) {
	        return new PendingConsequenceFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.include_resolved = source["include_resolved"];
	        this.since_year = source["since_year"];
	        this.since_month = source["since_month"];
	    }
	}
	export class PendingConsequences {
	    year: number;
	    month: number;
	    items: PendingConsequence[];
	    include_resolved: boolean;
	    since_year?: number;
	    since_month?: number;
	    active_count: number;
	    resolved_count: number;
	
	    static createFrom(source: any = {}) {
	        return new PendingConsequences(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.items = this.convertValues(source["items"], PendingConsequence);
	        this.include_resolved = source["include_resolved"];
	        this.since_year = source["since_year"];
	        this.since_month = source["since_month"];
	        this.active_count = source["active_count"];
	        this.resolved_count = source["resolved_count"];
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
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	
	export class TickResult {
	    silo: Silo;
	    agent: Agent;
	    agent_stats: AgentStats;
	    available_actions?: PlayerActionMeta[];
	    world?: WorldView;
	    logs: string[];
	    stories: StoryEvent[];
	    game_over: boolean;
	    ending_narrative?: string;
	
	    static createFrom(source: any = {}) {
	        return new TickResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.silo = this.convertValues(source["silo"], Silo);
	        this.agent = this.convertValues(source["agent"], Agent);
	        this.agent_stats = this.convertValues(source["agent_stats"], AgentStats);
	        this.available_actions = this.convertValues(source["available_actions"], PlayerActionMeta);
	        this.world = this.convertValues(source["world"], WorldView);
	        this.logs = source["logs"];
	        this.stories = this.convertValues(source["stories"], StoryEvent);
	        this.game_over = source["game_over"];
	        this.ending_narrative = source["ending_narrative"];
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

export namespace service {
	
	export class LlmContextConfig {
	    level: string;
	    personal_memory: boolean;
	    protocol_clauses: boolean;
	    peer_silo_intel: boolean;
	    event_summary_limit: number;
	
	    static createFrom(source: any = {}) {
	        return new LlmContextConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.personal_memory = source["personal_memory"];
	        this.protocol_clauses = source["protocol_clauses"];
	        this.peer_silo_intel = source["peer_silo_intel"];
	        this.event_summary_limit = source["event_summary_limit"];
	    }
	}
	export class LlmStatus {
	    enabled: boolean;
	    mode: string;
	    level: string;
	    context: LlmContextConfig;
	    model?: string;
	    log_entries: number;
	    advisor_error?: string;
	
	    static createFrom(source: any = {}) {
	        return new LlmStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.mode = source["mode"];
	        this.level = source["level"];
	        this.context = this.convertValues(source["context"], LlmContextConfig);
	        this.model = source["model"];
	        this.log_entries = source["log_entries"];
	        this.advisor_error = source["advisor_error"];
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

