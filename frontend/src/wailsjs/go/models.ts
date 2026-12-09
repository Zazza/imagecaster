export namespace adjust {
	
	export class AutoStats {
	    black_point: number;
	    white_point: number;
	    gamma: number;
	    temperature: number;
	
	    static createFrom(source: any = {}) {
	        return new AutoStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.black_point = source["black_point"];
	        this.white_point = source["white_point"];
	        this.gamma = source["gamma"];
	        this.temperature = source["temperature"];
	    }
	}
	export class Params {
	    brightness: number;
	    contrast: number;
	    black_point: number;
	    white_point: number;
	    gamma: number;
	    saturation: number;
	    temperature: number;
	    balance_r: number;
	    balance_g: number;
	    balance_b: number;
	    sharpen: number;
	    vignette: number;
	
	    static createFrom(source: any = {}) {
	        return new Params(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.brightness = source["brightness"];
	        this.contrast = source["contrast"];
	        this.black_point = source["black_point"];
	        this.white_point = source["white_point"];
	        this.gamma = source["gamma"];
	        this.saturation = source["saturation"];
	        this.temperature = source["temperature"];
	        this.balance_r = source["balance_r"];
	        this.balance_g = source["balance_g"];
	        this.balance_b = source["balance_b"];
	        this.sharpen = source["sharpen"];
	        this.vignette = source["vignette"];
	    }
	}

}

export namespace bodyshape {
	
	export class Params {
	    width?: number;
	    height?: number;
	
	    static createFrom(source: any = {}) {
	        return new Params(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	}
	export class Point {
	    X: number;
	    Y: number;
	
	    static createFrom(source: any = {}) {
	        return new Point(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.X = source["X"];
	        this.Y = source["Y"];
	    }
	}

}

export namespace faceguard {
	
	export class Point {
	    X: number;
	    Y: number;
	
	    static createFrom(source: any = {}) {
	        return new Point(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.X = source["X"];
	        this.Y = source["Y"];
	    }
	}
	export class Retouch {
	    under_eyes?: boolean;
	    teeth?: boolean;
	    eye_whites?: boolean;
	    eye_color?: string;
	    light?: boolean;
	    skin_tone?: string;
	    skin_lightness?: number;
	    face_width?: number;
	    head_size?: number;
	    head_shift?: number;
	
	    static createFrom(source: any = {}) {
	        return new Retouch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.under_eyes = source["under_eyes"];
	        this.teeth = source["teeth"];
	        this.eye_whites = source["eye_whites"];
	        this.eye_color = source["eye_color"];
	        this.light = source["light"];
	        this.skin_tone = source["skin_tone"];
	        this.skin_lightness = source["skin_lightness"];
	        this.face_width = source["face_width"];
	        this.head_size = source["head_size"];
	        this.head_shift = source["head_shift"];
	    }
	}

}

export namespace filebrowser {
	
	export class FileEntry {
	    name: string;
	    path: string;
	    is_dir: boolean;
	    size: number;
	    mod_time: string;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.is_dir = source["is_dir"];
	        this.size = source["size"];
	        this.mod_time = source["mod_time"];
	    }
	}

}

export namespace finish {
	
	export class Params {
	    ratio?: string;
	    fit?: string;
	    offset?: number;
	    frame?: string;
	    caption?: string;
	    caption_pos?: string;
	    caption_size?: string;
	
	    static createFrom(source: any = {}) {
	        return new Params(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ratio = source["ratio"];
	        this.fit = source["fit"];
	        this.offset = source["offset"];
	        this.frame = source["frame"];
	        this.caption = source["caption"];
	        this.caption_pos = source["caption_pos"];
	        this.caption_size = source["caption_size"];
	    }
	}

}

export namespace generation {
	
	export class AnalyzePrompts {
	    system_prompt: string;
	    single_prompt: string;
	    describe_prompt: string;
	
	    static createFrom(source: any = {}) {
	        return new AnalyzePrompts(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.system_prompt = source["system_prompt"];
	        this.single_prompt = source["single_prompt"];
	        this.describe_prompt = source["describe_prompt"];
	    }
	}
	export class PostEditorParams {
	    model: string;
	    loras: preset.LoRAEntry[];
	
	    static createFrom(source: any = {}) {
	        return new PostEditorParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.model = source["model"];
	        this.loras = this.convertValues(source["loras"], preset.LoRAEntry);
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
	export class ApplyLookParams {
	    change_scene?: boolean;
	    editor?: PostEditorParams;
	    image_base64: string;
	    text: string;
	    strength: number;
	    seed?: number;
	
	    static createFrom(source: any = {}) {
	        return new ApplyLookParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.change_scene = source["change_scene"];
	        this.editor = this.convertValues(source["editor"], PostEditorParams);
	        this.image_base64 = source["image_base64"];
	        this.text = source["text"];
	        this.strength = source["strength"];
	        this.seed = source["seed"];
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
	export class RecipeStep {
	    preset_id: number;
	    name: string;
	    strength: number;
	
	    static createFrom(source: any = {}) {
	        return new RecipeStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.preset_id = source["preset_id"];
	        this.name = source["name"];
	        this.strength = source["strength"];
	    }
	}
	export class CompiledRecipe {
	    steps: RecipeStep[];
	    adjust: adjust.Params;
	    source_text?: string;
	
	    static createFrom(source: any = {}) {
	        return new CompiledRecipe(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steps = this.convertValues(source["steps"], RecipeStep);
	        this.adjust = this.convertValues(source["adjust"], adjust.Params);
	        this.source_text = source["source_text"];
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
	export class CustomStep {
	    preset_id: number;
	    denoising_strength: number;
	    loras?: string;
	    resolution_id?: number;
	
	    static createFrom(source: any = {}) {
	        return new CustomStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.preset_id = source["preset_id"];
	        this.denoising_strength = source["denoising_strength"];
	        this.loras = source["loras"];
	        this.resolution_id = source["resolution_id"];
	    }
	}
	export class EditImageParams {
	    editor?: PostEditorParams;
	    image_base64: string;
	    reference_image_base64?: string;
	    instruction: string;
	    style_preset_id?: number;
	    style_tags?: boolean;
	    loras?: preset.LoRAEntry[];
	    output_mode?: string;
	    resolution_id?: number;
	    seed?: number;
	    model?: string;
	
	    static createFrom(source: any = {}) {
	        return new EditImageParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.editor = this.convertValues(source["editor"], PostEditorParams);
	        this.image_base64 = source["image_base64"];
	        this.reference_image_base64 = source["reference_image_base64"];
	        this.instruction = source["instruction"];
	        this.style_preset_id = source["style_preset_id"];
	        this.style_tags = source["style_tags"];
	        this.loras = this.convertValues(source["loras"], preset.LoRAEntry);
	        this.output_mode = source["output_mode"];
	        this.resolution_id = source["resolution_id"];
	        this.seed = source["seed"];
	        this.model = source["model"];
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
	export class PersonOverride {
	    name: string;
	    face_swap?: boolean;
	    loras?: Record<string, string>;
	    face_swap_name?: string;
	    lora?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PersonOverride(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.face_swap = source["face_swap"];
	        this.loras = source["loras"];
	        this.face_swap_name = source["face_swap_name"];
	        this.lora = source["lora"];
	    }
	}
	export class GenerateCompoundImageParams {
	    compound_preset_id: number;
	    extra_prompt: string;
	    extra_negative_prompt: string;
	    resolution_id?: number;
	    hires_profile_id?: number;
	    steps?: CustomStep[];
	    seed?: number;
	    idea?: string;
	    idea_negative?: string;
	    person?: PersonOverride;
	    scene_prompt?: string;
	    width?: number;
	    height?: number;
	
	    static createFrom(source: any = {}) {
	        return new GenerateCompoundImageParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.compound_preset_id = source["compound_preset_id"];
	        this.extra_prompt = source["extra_prompt"];
	        this.extra_negative_prompt = source["extra_negative_prompt"];
	        this.resolution_id = source["resolution_id"];
	        this.hires_profile_id = source["hires_profile_id"];
	        this.steps = this.convertValues(source["steps"], CustomStep);
	        this.seed = source["seed"];
	        this.idea = source["idea"];
	        this.idea_negative = source["idea_negative"];
	        this.person = this.convertValues(source["person"], PersonOverride);
	        this.scene_prompt = source["scene_prompt"];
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
	export class PresetOverrides {
	    sampler?: string;
	    schedule_type?: string;
	    steps?: number;
	    cfg_scale?: number;
	    clip_skip?: number;
	    model_name?: string;
	    loras?: string;
	    person?: PersonOverride;
	
	    static createFrom(source: any = {}) {
	        return new PresetOverrides(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sampler = source["sampler"];
	        this.schedule_type = source["schedule_type"];
	        this.steps = source["steps"];
	        this.cfg_scale = source["cfg_scale"];
	        this.clip_skip = source["clip_skip"];
	        this.model_name = source["model_name"];
	        this.loras = source["loras"];
	        this.person = this.convertValues(source["person"], PersonOverride);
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
	export class GenerateFromImageParams {
	    editor?: PostEditorParams;
	    image_base64: string;
	    mode: string;
	    gen_mode: string;
	    output_mode?: string;
	    preset_id: number;
	    compound_preset_id: number;
	    denoising_strength: number;
	    tags: string;
	    extra_negative_prompt: string;
	    preserve_identity: boolean;
	    resolution_id?: number;
	    hires_profile_id?: number;
	    seed?: number;
	    overrides?: PresetOverrides;
	    mask_base64?: string;
	    mask_strict?: boolean;
	    keep_color?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GenerateFromImageParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.editor = this.convertValues(source["editor"], PostEditorParams);
	        this.image_base64 = source["image_base64"];
	        this.mode = source["mode"];
	        this.gen_mode = source["gen_mode"];
	        this.output_mode = source["output_mode"];
	        this.preset_id = source["preset_id"];
	        this.compound_preset_id = source["compound_preset_id"];
	        this.denoising_strength = source["denoising_strength"];
	        this.tags = source["tags"];
	        this.extra_negative_prompt = source["extra_negative_prompt"];
	        this.preserve_identity = source["preserve_identity"];
	        this.resolution_id = source["resolution_id"];
	        this.hires_profile_id = source["hires_profile_id"];
	        this.seed = source["seed"];
	        this.overrides = this.convertValues(source["overrides"], PresetOverrides);
	        this.mask_base64 = source["mask_base64"];
	        this.mask_strict = source["mask_strict"];
	        this.keep_color = source["keep_color"];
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
	export class GenerateImageParams {
	    preset_id: number;
	    extra_prompt: string;
	    extra_negative_prompt: string;
	    resolution_id?: number;
	    hires_profile_id?: number;
	    seed?: number;
	    overrides?: PresetOverrides;
	    idea?: string;
	    idea_negative?: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerateImageParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.preset_id = source["preset_id"];
	        this.extra_prompt = source["extra_prompt"];
	        this.extra_negative_prompt = source["extra_negative_prompt"];
	        this.resolution_id = source["resolution_id"];
	        this.hires_profile_id = source["hires_profile_id"];
	        this.seed = source["seed"];
	        this.overrides = this.convertValues(source["overrides"], PresetOverrides);
	        this.idea = source["idea"];
	        this.idea_negative = source["idea_negative"];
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
	export class GenerateImageResult {
	    image: string;
	    parameters: number[];
	    info: number[];
	    hires_fix_skipped: boolean;
	    hires_fix_manual: boolean;
	    quality_upscale_skipped?: boolean;
	    quality_redenoise_skipped?: boolean;
	    idea_prompt?: string;
	    idea_negative_prompt?: string;
	    effective_prompt: string;
	    effective_negative_prompt: string;
	    detected_object?: string;
	    session_item_id?: number;
	    face_swap?: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerateImageResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image = source["image"];
	        this.parameters = source["parameters"];
	        this.info = source["info"];
	        this.hires_fix_skipped = source["hires_fix_skipped"];
	        this.hires_fix_manual = source["hires_fix_manual"];
	        this.quality_upscale_skipped = source["quality_upscale_skipped"];
	        this.quality_redenoise_skipped = source["quality_redenoise_skipped"];
	        this.idea_prompt = source["idea_prompt"];
	        this.idea_negative_prompt = source["idea_negative_prompt"];
	        this.effective_prompt = source["effective_prompt"];
	        this.effective_negative_prompt = source["effective_negative_prompt"];
	        this.detected_object = source["detected_object"];
	        this.session_item_id = source["session_item_id"];
	        this.face_swap = source["face_swap"];
	    }
	}
	export class GenerateSDPromptParams {
	    preset_id: number;
	    description: string;
	    negative: string;
	    overrides?: PresetOverrides;
	
	    static createFrom(source: any = {}) {
	        return new GenerateSDPromptParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.preset_id = source["preset_id"];
	        this.description = source["description"];
	        this.negative = source["negative"];
	        this.overrides = this.convertValues(source["overrides"], PresetOverrides);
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
	export class GenerateSDPromptResult {
	    prompt: string;
	    negative_prompt: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerateSDPromptResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.prompt = source["prompt"];
	        this.negative_prompt = source["negative_prompt"];
	    }
	}
	export class ObjectEditParams {
	    editor?: PostEditorParams;
	    image_base64: string;
	    mask_base64: string;
	    op: string;
	    replacement: string;
	    object: string;
	    seed?: number;
	
	    static createFrom(source: any = {}) {
	        return new ObjectEditParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.editor = this.convertValues(source["editor"], PostEditorParams);
	        this.image_base64 = source["image_base64"];
	        this.mask_base64 = source["mask_base64"];
	        this.op = source["op"];
	        this.replacement = source["replacement"];
	        this.object = source["object"];
	        this.seed = source["seed"];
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
	
	
	
	
	export class RepairParams {
	    editor?: PostEditorParams;
	    image_base64: string;
	    mask_base64: string;
	    strength: number;
	    seed?: number;
	
	    static createFrom(source: any = {}) {
	        return new RepairParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.editor = this.convertValues(source["editor"], PostEditorParams);
	        this.image_base64 = source["image_base64"];
	        this.mask_base64 = source["mask_base64"];
	        this.strength = source["strength"];
	        this.seed = source["seed"];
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
	export class SourcePosePlanParams {
	    image_base64: string;
	    wish: string;
	    count: number;
	    locale: string;
	    hair_only?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SourcePosePlanParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image_base64 = source["image_base64"];
	        this.wish = source["wish"];
	        this.count = source["count"];
	        this.locale = source["locale"];
	        this.hair_only = source["hair_only"];
	    }
	}
	export class UpscaleImageParams {
	    image_base64: string;
	    gen_info: string;
	    preset_id: number;
	
	    static createFrom(source: any = {}) {
	        return new UpscaleImageParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image_base64 = source["image_base64"];
	        this.gen_info = source["gen_info"];
	        this.preset_id = source["preset_id"];
	    }
	}

}

export namespace importexport {
	
	export class PresetData {
	    name: string;
	    preset_type: string;
	    type_name: string;
	    prompt: string;
	    negative_prompt: string;
	    sampler: string;
	    schedule_type: string;
	    steps: number;
	    cfg_scale: number;
	    model_name: string;
	    seed?: number;
	    denoising_strength?: number;
	    clip_skip?: number;
	    batch_size?: number;
	    batch_count?: number;
	    vae: string;
	    tags: string;
	    loras: string;
	    source_file?: string;
	
	    static createFrom(source: any = {}) {
	        return new PresetData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.preset_type = source["preset_type"];
	        this.type_name = source["type_name"];
	        this.prompt = source["prompt"];
	        this.negative_prompt = source["negative_prompt"];
	        this.sampler = source["sampler"];
	        this.schedule_type = source["schedule_type"];
	        this.steps = source["steps"];
	        this.cfg_scale = source["cfg_scale"];
	        this.model_name = source["model_name"];
	        this.seed = source["seed"];
	        this.denoising_strength = source["denoising_strength"];
	        this.clip_skip = source["clip_skip"];
	        this.batch_size = source["batch_size"];
	        this.batch_count = source["batch_count"];
	        this.vae = source["vae"];
	        this.tags = source["tags"];
	        this.loras = source["loras"];
	        this.source_file = source["source_file"];
	    }
	}
	export class CompoundStepExportData {
	    step_order: number;
	    denoising_strength: number;
	    loras: string;
	    preset: PresetData;
	
	    static createFrom(source: any = {}) {
	        return new CompoundStepExportData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.step_order = source["step_order"];
	        this.denoising_strength = source["denoising_strength"];
	        this.loras = source["loras"];
	        this.preset = this.convertValues(source["preset"], PresetData);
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
	export class CompoundExportData {
	    name: string;
	    description: string;
	    steps: CompoundStepExportData[];
	
	    static createFrom(source: any = {}) {
	        return new CompoundExportData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.steps = this.convertValues(source["steps"], CompoundStepExportData);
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
	export class ImportFileError {
	    file: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportFileError(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.error = source["error"];
	    }
	}
	export class CompoundImportPreview {
	    pipelines: CompoundExportData[];
	    total: number;
	    errors?: ImportFileError[];
	
	    static createFrom(source: any = {}) {
	        return new CompoundImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelines = this.convertValues(source["pipelines"], CompoundExportData);
	        this.total = source["total"];
	        this.errors = this.convertValues(source["errors"], ImportFileError);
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
	
	export class ExportImageParams {
	    image_base64: string;
	    format: string;
	    width: number;
	    height: number;
	    lock_ratio: boolean;
	    quality: number;
	    interpolation: string;
	    adjust?: adjust.Params;
	    finish?: finish.Params;
	    filename: string;
	    output_dir?: string;
	    retouch?: faceguard.Retouch;
	    face_points?: faceguard.Point[];
	    body?: bodyshape.Params;
	    body_points?: bodyshape.Point[];
	    overwrite?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ExportImageParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image_base64 = source["image_base64"];
	        this.format = source["format"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.lock_ratio = source["lock_ratio"];
	        this.quality = source["quality"];
	        this.interpolation = source["interpolation"];
	        this.adjust = this.convertValues(source["adjust"], adjust.Params);
	        this.finish = this.convertValues(source["finish"], finish.Params);
	        this.filename = source["filename"];
	        this.output_dir = source["output_dir"];
	        this.retouch = this.convertValues(source["retouch"], faceguard.Retouch);
	        this.face_points = this.convertValues(source["face_points"], faceguard.Point);
	        this.body = this.convertValues(source["body"], bodyshape.Params);
	        this.body_points = this.convertValues(source["body_points"], bodyshape.Point);
	        this.overwrite = source["overwrite"];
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
	
	export class ImportPreview {
	    presets: PresetData[];
	    total: number;
	    errors?: ImportFileError[];
	
	    static createFrom(source: any = {}) {
	        return new ImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.presets = this.convertValues(source["presets"], PresetData);
	        this.total = source["total"];
	        this.errors = this.convertValues(source["errors"], ImportFileError);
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

export namespace kids {
	
	export class CategoryInfo {
	    name: string;
	    label: string;
	    alwaysOn: boolean;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CategoryInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.label = source["label"];
	        this.alwaysOn = source["alwaysOn"];
	        this.enabled = source["enabled"];
	    }
	}

}

export namespace logger {
	
	export class Entry {
	    id: number;
	    level: string;
	    message: string;
	    timestamp: string;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.level = source["level"];
	        this.message = source["message"];
	        this.timestamp = source["timestamp"];
	    }
	}

}

export namespace main {
	
	export class ObjectMaskStatus {
	    ready: boolean;
	    encoder_url: string;
	    decoder_url: string;
	
	    static createFrom(source: any = {}) {
	        return new ObjectMaskStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ready = source["ready"];
	        this.encoder_url = source["encoder_url"];
	        this.decoder_url = source["decoder_url"];
	    }
	}
	export class PostBody {
	    points: bodyshape.Point[];
	    skip?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PostBody(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.points = this.convertValues(source["points"], bodyshape.Point);
	        this.skip = source["skip"];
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
	export class PostFace {
	    points: faceguard.Point[];
	    skip?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PostFace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.points = this.convertValues(source["points"], faceguard.Point);
	        this.skip = source["skip"];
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
	export class StylistCollectionItem {
	    id: number;
	    plan: stylist.SuggestResult;
	    job_ids?: number[];
	
	    static createFrom(source: any = {}) {
	        return new StylistCollectionItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.plan = this.convertValues(source["plan"], stylist.SuggestResult);
	        this.job_ids = source["job_ids"];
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
	export class StylistShootRequest {
	    face_pass?: boolean;
	    face_restore_blend?: number;
	    person: string;
	    no_lora?: boolean;
	    appearance: string;
	    garment: string;
	    garment_outfit: string;
	    series: stylist.Series[];
	    face_swap: boolean;
	    seed?: number;
	    base?: string;
	    pipeline?: number;
	    preset?: number;
	    overrides?: generation.PresetOverrides;
	    size?: string;
	
	    static createFrom(source: any = {}) {
	        return new StylistShootRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.face_pass = source["face_pass"];
	        this.face_restore_blend = source["face_restore_blend"];
	        this.person = source["person"];
	        this.no_lora = source["no_lora"];
	        this.appearance = source["appearance"];
	        this.garment = source["garment"];
	        this.garment_outfit = source["garment_outfit"];
	        this.series = this.convertValues(source["series"], stylist.Series);
	        this.face_swap = source["face_swap"];
	        this.seed = source["seed"];
	        this.base = source["base"];
	        this.pipeline = source["pipeline"];
	        this.preset = source["preset"];
	        this.overrides = this.convertValues(source["overrides"], generation.PresetOverrides);
	        this.size = source["size"];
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
	export class StylistCollectionRequest {
	    request_id: string;
	    count: number;
	    suggest: stylist.SuggestRequest;
	    shoot: StylistShootRequest;
	    session_id?: number;
	
	    static createFrom(source: any = {}) {
	        return new StylistCollectionRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.request_id = source["request_id"];
	        this.count = source["count"];
	        this.suggest = this.convertValues(source["suggest"], stylist.SuggestRequest);
	        this.shoot = this.convertValues(source["shoot"], StylistShootRequest);
	        this.session_id = source["session_id"];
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
	export class StylistCollection {
	    planning_job_id?: number;
	    revision: number;
	    status: string;
	    count: number;
	    request: StylistCollectionRequest;
	    items: StylistCollectionItem[];
	    error: string;
	    launch_ids?: number[];
	    pending_item_id?: number;
	
	    static createFrom(source: any = {}) {
	        return new StylistCollection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.planning_job_id = source["planning_job_id"];
	        this.revision = source["revision"];
	        this.status = source["status"];
	        this.count = source["count"];
	        this.request = this.convertValues(source["request"], StylistCollectionRequest);
	        this.items = this.convertValues(source["items"], StylistCollectionItem);
	        this.error = source["error"];
	        this.launch_ids = source["launch_ids"];
	        this.pending_item_id = source["pending_item_id"];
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
	
	
	export class StylistEditParams {
	    restore_mask_base64?: string;
	    restore_stage?: string;
	    restore_aligned?: boolean;
	    job_id: number;
	    instruction: string;
	    editor?: generation.PostEditorParams;
	
	    static createFrom(source: any = {}) {
	        return new StylistEditParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.restore_mask_base64 = source["restore_mask_base64"];
	        this.restore_stage = source["restore_stage"];
	        this.restore_aligned = source["restore_aligned"];
	        this.job_id = source["job_id"];
	        this.instruction = source["instruction"];
	        this.editor = this.convertValues(source["editor"], generation.PostEditorParams);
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
	export class StylistFrame {
	    face_pass?: string;
	    job_id: number;
	    status: string;
	    item_id: number;
	    error: string;
	    shot: string;
	    face_swap: string;
	    garment?: string;
	    anatomy_warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new StylistFrame(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.face_pass = source["face_pass"];
	        this.job_id = source["job_id"];
	        this.status = source["status"];
	        this.item_id = source["item_id"];
	        this.error = source["error"];
	        this.shot = source["shot"];
	        this.face_swap = source["face_swap"];
	        this.garment = source["garment"];
	        this.anatomy_warning = source["anatomy_warning"];
	    }
	}
	export class StylistPlanResult {
	    series: stylist.Series[];
	    warnings: string[];
	    used_llm: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StylistPlanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.series = this.convertValues(source["series"], stylist.Series);
	        this.warnings = source["warnings"];
	        this.used_llm = source["used_llm"];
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
	export class StylistPlanningRequest {
	    client_state?: number[];
	    mode: string;
	    plan: stylist.PlanRequest;
	    suggest: stylist.SuggestRequest;
	    index: number;
	    collection_request_id?: string;
	
	    static createFrom(source: any = {}) {
	        return new StylistPlanningRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.client_state = source["client_state"];
	        this.mode = source["mode"];
	        this.plan = this.convertValues(source["plan"], stylist.PlanRequest);
	        this.suggest = this.convertValues(source["suggest"], stylist.SuggestRequest);
	        this.index = source["index"];
	        this.collection_request_id = source["collection_request_id"];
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
	export class StylistRestoreDetailsParams {
	    job_id: number;
	    stage: string;
	    mask_base64: string;
	    aligned: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StylistRestoreDetailsParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.job_id = source["job_id"];
	        this.stage = source["stage"];
	        this.mask_base64 = source["mask_base64"];
	        this.aligned = source["aligned"];
	    }
	}
	export class StylistSeriesResult {
	    series: stylist.Series;
	    warnings: string[];
	    used_llm: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StylistSeriesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.series = this.convertValues(source["series"], stylist.Series);
	        this.warnings = source["warnings"];
	        this.used_llm = source["used_llm"];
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
	
	export class StylistSourceShootRequest {
	    person?: string;
	    base?: string;
	    no_lora?: boolean;
	    hair_only?: boolean;
	    face_swap?: boolean;
	    image_base64: string;
	    instructions: string[];
	    editor?: generation.PostEditorParams;
	
	    static createFrom(source: any = {}) {
	        return new StylistSourceShootRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.person = source["person"];
	        this.base = source["base"];
	        this.no_lora = source["no_lora"];
	        this.hair_only = source["hair_only"];
	        this.face_swap = source["face_swap"];
	        this.image_base64 = source["image_base64"];
	        this.instructions = source["instructions"];
	        this.editor = this.convertValues(source["editor"], generation.PostEditorParams);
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
	export class StylistSourceShootResult {
	    job_ids: number[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new StylistSourceShootResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.job_ids = source["job_ids"];
	        this.error = source["error"];
	    }
	}

}

export namespace people {
	
	export class SetAddRequest {
	    path: string;
	    key: string;
	    face_index?: number;
	    confirm: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SetAddRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.key = source["key"];
	        this.face_index = source["face_index"];
	        this.confirm = source["confirm"];
	    }
	}
	export class SetFace {
	    box: number[];
	    similarity?: number;
	
	    static createFrom(source: any = {}) {
	        return new SetFace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.box = source["box"];
	        this.similarity = source["similarity"];
	    }
	}
	export class SetAddResult {
	    photo?: preset.PersonPhoto;
	    warnings?: string[];
	    pick_face?: boolean;
	    confirm?: string;
	    faces?: SetFace[];
	    preview?: string;
	
	    static createFrom(source: any = {}) {
	        return new SetAddResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.photo = this.convertValues(source["photo"], preset.PersonPhoto);
	        this.warnings = source["warnings"];
	        this.pick_face = source["pick_face"];
	        this.confirm = source["confirm"];
	        this.faces = this.convertValues(source["faces"], SetFace);
	        this.preview = source["preview"];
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
	
	export class SetSummary {
	    key: string;
	    count: number;
	    front: number;
	    half: number;
	    profile: number;
	    last_added: string;
	    added: string[];
	
	    static createFrom(source: any = {}) {
	        return new SetSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.count = source["count"];
	        this.front = source["front"];
	        this.half = source["half"];
	        this.profile = source["profile"];
	        this.last_added = source["last_added"];
	        this.added = source["added"];
	    }
	}

}

export namespace preset {
	
	export class Preset {
	    id: number;
	    name: string;
	    preset_type: string;
	    prompt: string;
	    negative_prompt: string;
	    sampler: string;
	    schedule_type: string;
	    steps: number;
	    cfg_scale: number;
	    model_name: string;
	    seed?: number;
	    denoising_strength?: number;
	    clip_skip?: number;
	    batch_size?: number;
	    batch_count?: number;
	    vae: string;
	    type_id?: number;
	    tags: string;
	    loras: string;
	    is_bundled: boolean;
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Preset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.preset_type = source["preset_type"];
	        this.prompt = source["prompt"];
	        this.negative_prompt = source["negative_prompt"];
	        this.sampler = source["sampler"];
	        this.schedule_type = source["schedule_type"];
	        this.steps = source["steps"];
	        this.cfg_scale = source["cfg_scale"];
	        this.model_name = source["model_name"];
	        this.seed = source["seed"];
	        this.denoising_strength = source["denoising_strength"];
	        this.clip_skip = source["clip_skip"];
	        this.batch_size = source["batch_size"];
	        this.batch_count = source["batch_count"];
	        this.vae = source["vae"];
	        this.type_id = source["type_id"];
	        this.tags = source["tags"];
	        this.loras = source["loras"];
	        this.is_bundled = source["is_bundled"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	}
	export class CompoundPresetStep {
	    id: number;
	    compound_preset_id: number;
	    step_order: number;
	    preset_id: number;
	    denoising_strength: number;
	    resolution_id?: number;
	    loras?: string;
	    preset?: Preset;
	
	    static createFrom(source: any = {}) {
	        return new CompoundPresetStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.compound_preset_id = source["compound_preset_id"];
	        this.step_order = source["step_order"];
	        this.preset_id = source["preset_id"];
	        this.denoising_strength = source["denoising_strength"];
	        this.resolution_id = source["resolution_id"];
	        this.loras = source["loras"];
	        this.preset = this.convertValues(source["preset"], Preset);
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
	export class CompoundPreset {
	    id: number;
	    name: string;
	    description: string;
	    steps: CompoundPresetStep[];
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new CompoundPreset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.steps = this.convertValues(source["steps"], CompoundPresetStep);
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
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
	
	export class ExportPreset {
	    id: number;
	    name: string;
	    format: string;
	    width: number;
	    height: number;
	    lock_ratio: boolean;
	    quality: number;
	    interpolation: string;
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportPreset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.format = source["format"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.lock_ratio = source["lock_ratio"];
	        this.quality = source["quality"];
	        this.interpolation = source["interpolation"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	}
	export class StepMeta {
	    step: number;
	    preset?: string;
	    op?: string;
	    model?: string;
	    denoise?: number;
	    loras?: string;
	
	    static createFrom(source: any = {}) {
	        return new StepMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.step = source["step"];
	        this.preset = source["preset"];
	        this.op = source["op"];
	        this.model = source["model"];
	        this.denoise = source["denoise"];
	        this.loras = source["loras"];
	    }
	}
	export class GenerationMeta {
	    preset_id?: number;
	    model?: string;
	    label?: string;
	    chain?: StepMeta[];
	    source_item?: number;
	
	    static createFrom(source: any = {}) {
	        return new GenerationMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.preset_id = source["preset_id"];
	        this.model = source["model"];
	        this.label = source["label"];
	        this.chain = this.convertValues(source["chain"], StepMeta);
	        this.source_item = source["source_item"];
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
	export class HiresProfile {
	    id: number;
	    name: string;
	    upscale: number;
	    denoising_strength: number;
	    upscaler: string;
	    is_builtin: boolean;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new HiresProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.upscale = source["upscale"];
	        this.denoising_strength = source["denoising_strength"];
	        this.upscaler = source["upscaler"];
	        this.is_builtin = source["is_builtin"];
	        this.created_at = source["created_at"];
	    }
	}
	export class HistoryFacet {
	    value: string;
	    name?: string;
	    count: number;
	    pipeline?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HistoryFacet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.name = source["name"];
	        this.count = source["count"];
	        this.pipeline = source["pipeline"];
	    }
	}
	export class HistoryFacets {
	    sessions: HistoryFacet[];
	    models: HistoryFacet[];
	    labels: HistoryFacet[];
	    kinds: HistoryFacet[];
	    shapes: HistoryFacet[];
	    periods: HistoryFacet[];
	
	    static createFrom(source: any = {}) {
	        return new HistoryFacets(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessions = this.convertValues(source["sessions"], HistoryFacet);
	        this.models = this.convertValues(source["models"], HistoryFacet);
	        this.labels = this.convertValues(source["labels"], HistoryFacet);
	        this.kinds = this.convertValues(source["kinds"], HistoryFacet);
	        this.shapes = this.convertValues(source["shapes"], HistoryFacet);
	        this.periods = this.convertValues(source["periods"], HistoryFacet);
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
	export class HistoryFilter {
	    session_ids: number[];
	    models: string[];
	    labels: string[];
	    kinds: string[];
	    shapes: string[];
	    search: string;
	    date_from: string;
	    date_to: string;
	    period_starts: Record<string, string>;
	    offset: number;
	    limit: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.session_ids = source["session_ids"];
	        this.models = source["models"];
	        this.labels = source["labels"];
	        this.kinds = source["kinds"];
	        this.shapes = source["shapes"];
	        this.search = source["search"];
	        this.date_from = source["date_from"];
	        this.date_to = source["date_to"];
	        this.period_starts = source["period_starts"];
	        this.offset = source["offset"];
	        this.limit = source["limit"];
	    }
	}
	export class HistoryItem {
	    id: number;
	    session_id: number;
	    file_name: string;
	    thumb_name: string;
	    source: string;
	    prompt: string;
	    negative_prompt: string;
	    sampler: string;
	    steps: number;
	    cfg_scale: number;
	    seed?: number;
	    denoising: number;
	    width: number;
	    height: number;
	    is_preview: boolean;
	    preset_id?: number;
	    is_active: boolean;
	    created_at: string;
	    meta?: GenerationMeta;
	    session_name: string;
	    kind: string;
	    model_name: string;
	    label: string;
	    shape: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.session_id = source["session_id"];
	        this.file_name = source["file_name"];
	        this.thumb_name = source["thumb_name"];
	        this.source = source["source"];
	        this.prompt = source["prompt"];
	        this.negative_prompt = source["negative_prompt"];
	        this.sampler = source["sampler"];
	        this.steps = source["steps"];
	        this.cfg_scale = source["cfg_scale"];
	        this.seed = source["seed"];
	        this.denoising = source["denoising"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.is_preview = source["is_preview"];
	        this.preset_id = source["preset_id"];
	        this.is_active = source["is_active"];
	        this.created_at = source["created_at"];
	        this.meta = this.convertValues(source["meta"], GenerationMeta);
	        this.session_name = source["session_name"];
	        this.kind = source["kind"];
	        this.model_name = source["model_name"];
	        this.label = source["label"];
	        this.shape = source["shape"];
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
	export class HistoryPage {
	    items: HistoryItem[];
	    total: number;
	    facets: HistoryFacets;
	
	    static createFrom(source: any = {}) {
	        return new HistoryPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], HistoryItem);
	        this.total = source["total"];
	        this.facets = this.convertValues(source["facets"], HistoryFacets);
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
	export class LoRAEntry {
	    name: string;
	    weight: number;
	    trigger?: string;
	
	    static createFrom(source: any = {}) {
	        return new LoRAEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.weight = source["weight"];
	        this.trigger = source["trigger"];
	    }
	}
	export class PersonPhoto {
	    id: number;
	    person_key: string;
	    file_name: string;
	    source_name: string;
	    width: number;
	    height: number;
	    face_height: number;
	    yaw: number;
	    sharpness: number;
	    added_at: string;
	
	    static createFrom(source: any = {}) {
	        return new PersonPhoto(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.person_key = source["person_key"];
	        this.file_name = source["file_name"];
	        this.source_name = source["source_name"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.face_height = source["face_height"];
	        this.yaw = source["yaw"];
	        this.sharpness = source["sharpness"];
	        this.added_at = source["added_at"];
	    }
	}
	export class PostRecipe {
	    id: number;
	    name: string;
	    steps: string;
	    adjust: string;
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new PostRecipe(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.steps = source["steps"];
	        this.adjust = source["adjust"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	}
	
	export class PresetInstallStatus {
	    id: number;
	    name: string;
	    installed: boolean;
	    missing_sd: string[];
	    missing_lora: string[];
	
	    static createFrom(source: any = {}) {
	        return new PresetInstallStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.installed = source["installed"];
	        this.missing_sd = source["missing_sd"];
	        this.missing_lora = source["missing_lora"];
	    }
	}
	export class PresetType {
	    id: number;
	    name: string;
	    description: string;
	    sort_order: number;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new PresetType(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.sort_order = source["sort_order"];
	        this.created_at = source["created_at"];
	    }
	}
	export class Resolution {
	    id: number;
	    name: string;
	    width: number;
	    height: number;
	    is_builtin: boolean;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Resolution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.is_builtin = source["is_builtin"];
	        this.created_at = source["created_at"];
	    }
	}
	export class SavedDescription {
	    id: number;
	    text: string;
	    name: string;
	    negative_prompt: string;
	    type: string;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new SavedDescription(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	        this.name = source["name"];
	        this.negative_prompt = source["negative_prompt"];
	        this.type = source["type"];
	        this.created_at = source["created_at"];
	    }
	}
	export class SessionInfo {
	    id: number;
	    name: string;
	    item_count: number;
	    created_at: string;
	    updated_at: string;
	    is_active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SessionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.item_count = source["item_count"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	        this.is_active = source["is_active"];
	    }
	}
	export class SessionItem {
	    id: number;
	    session_id: number;
	    file_name: string;
	    thumb_name: string;
	    source: string;
	    prompt: string;
	    negative_prompt: string;
	    sampler: string;
	    steps: number;
	    cfg_scale: number;
	    seed?: number;
	    denoising: number;
	    width: number;
	    height: number;
	    is_preview: boolean;
	    preset_id?: number;
	    is_active: boolean;
	    created_at: string;
	    meta?: GenerationMeta;
	
	    static createFrom(source: any = {}) {
	        return new SessionItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.session_id = source["session_id"];
	        this.file_name = source["file_name"];
	        this.thumb_name = source["thumb_name"];
	        this.source = source["source"];
	        this.prompt = source["prompt"];
	        this.negative_prompt = source["negative_prompt"];
	        this.sampler = source["sampler"];
	        this.steps = source["steps"];
	        this.cfg_scale = source["cfg_scale"];
	        this.seed = source["seed"];
	        this.denoising = source["denoising"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.is_preview = source["is_preview"];
	        this.preset_id = source["preset_id"];
	        this.is_active = source["is_active"];
	        this.created_at = source["created_at"];
	        this.meta = this.convertValues(source["meta"], GenerationMeta);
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
	
	export class StylistPlan {
	    id: number;
	    name: string;
	    plan: string;
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new StylistPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.plan = source["plan"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	}

}

export namespace queue {
	
	export class Job {
	    id: number;
	    type: string;
	    status: string;
	    params: string;
	    progress: number;
	    progress_detail: string;
	    result: string;
	    error: string;
	    source: string;
	    created_at: string;
	    started_at?: string;
	    completed_at?: string;
	    retry_count: number;
	    max_retries: number;
	    next_retry?: string;
	
	    static createFrom(source: any = {}) {
	        return new Job(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.status = source["status"];
	        this.params = source["params"];
	        this.progress = source["progress"];
	        this.progress_detail = source["progress_detail"];
	        this.result = source["result"];
	        this.error = source["error"];
	        this.source = source["source"];
	        this.created_at = source["created_at"];
	        this.started_at = source["started_at"];
	        this.completed_at = source["completed_at"];
	        this.retry_count = source["retry_count"];
	        this.max_retries = source["max_retries"];
	        this.next_retry = source["next_retry"];
	    }
	}

}

export namespace sd {
	
	export class LoRA {
	    name: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new LoRA(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}
	export class SDModel {
	    title: string;
	    model_name: string;
	    hash: string;
	    config: string;
	
	    static createFrom(source: any = {}) {
	        return new SDModel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.model_name = source["model_name"];
	        this.hash = source["hash"];
	        this.config = source["config"];
	    }
	}
	export class Sampler {
	    name: string;
	    aliases: string[];
	
	    static createFrom(source: any = {}) {
	        return new Sampler(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.aliases = source["aliases"];
	    }
	}
	export class Scheduler {
	    name: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new Scheduler(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.label = source["label"];
	    }
	}
	export class Upscaler {
	    name: string;
	    model_name: string;
	    scale: number;
	
	    static createFrom(source: any = {}) {
	        return new Upscaler(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.model_name = source["model_name"];
	        this.scale = source["scale"];
	    }
	}
	export class VAE {
	    model_name: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new VAE(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.model_name = source["model_name"];
	        this.path = source["path"];
	    }
	}

}

export namespace serverclient {
	
	export class CatalogFaceSwap {
	    note: string;
	    note_ru?: string;
	    files: CatalogModule[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogFaceSwap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.note = source["note"];
	        this.note_ru = source["note_ru"];
	        this.files = this.convertValues(source["files"], CatalogModule);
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
	export class CatalogTrainBase {
	    base: string;
	    files: CatalogModule[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogTrainBase(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.base = source["base"];
	        this.files = this.convertValues(source["files"], CatalogModule);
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
	export class CatalogLoRA {
	    name: string;
	    base: string;
	    category: string;
	    default_weight: number;
	    category_ru?: string;
	    description: string;
	    description_ru?: string;
	    url?: string;
	    size_mb: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogLoRA(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.base = source["base"];
	        this.category = source["category"];
	        this.default_weight = source["default_weight"];
	        this.category_ru = source["category_ru"];
	        this.description = source["description"];
	        this.description_ru = source["description_ru"];
	        this.url = source["url"];
	        this.size_mb = source["size_mb"];
	    }
	}
	export class CatalogVariant {
	    id: string;
	    label: string;
	    filename: string;
	    url: string;
	    size_gb: number;
	    default?: boolean;
	    save_as: string;
	    vram_gb: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogVariant(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.filename = source["filename"];
	        this.url = source["url"];
	        this.size_gb = source["size_gb"];
	        this.default = source["default"];
	        this.save_as = source["save_as"];
	        this.vram_gb = source["vram_gb"];
	    }
	}
	export class CatalogModule {
	    type: string;
	    filename: string;
	    url: string;
	    size_gb: number;
	    sha256?: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogModule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.filename = source["filename"];
	        this.url = source["url"];
	        this.size_gb = source["size_gb"];
	        this.sha256 = source["sha256"];
	    }
	}
	export class CatalogSDModel {
	    name: string;
	    base: string;
	    category: string;
	    category_ru?: string;
	    description: string;
	    description_ru?: string;
	    url?: string;
	    size_gb: number;
	    recommended?: boolean;
	    filename?: string;
	    modules?: CatalogModule[];
	    presets?: string;
	    variants?: CatalogVariant[];
	    fast_cache?: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogSDModel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.base = source["base"];
	        this.category = source["category"];
	        this.category_ru = source["category_ru"];
	        this.description = source["description"];
	        this.description_ru = source["description_ru"];
	        this.url = source["url"];
	        this.size_gb = source["size_gb"];
	        this.recommended = source["recommended"];
	        this.filename = source["filename"];
	        this.modules = this.convertValues(source["modules"], CatalogModule);
	        this.presets = source["presets"];
	        this.variants = this.convertValues(source["variants"], CatalogVariant);
	        this.fast_cache = source["fast_cache"];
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
	export class CatalogModel {
	    caption_only?: boolean;
	    name: string;
	    description: string;
	    description_ru?: string;
	    size_gb: number;
	    recommended?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CatalogModel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.caption_only = source["caption_only"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.description_ru = source["description_ru"];
	        this.size_gb = source["size_gb"];
	        this.recommended = source["recommended"];
	    }
	}
	export class Catalog {
	    llm_generate: CatalogModel[];
	    llm_vision: CatalogModel[];
	    sd_models: CatalogSDModel[];
	    lora: CatalogLoRA[];
	    train: CatalogTrainBase[];
	    face_swap: CatalogFaceSwap;
	
	    static createFrom(source: any = {}) {
	        return new Catalog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.llm_generate = this.convertValues(source["llm_generate"], CatalogModel);
	        this.llm_vision = this.convertValues(source["llm_vision"], CatalogModel);
	        this.sd_models = this.convertValues(source["sd_models"], CatalogSDModel);
	        this.lora = this.convertValues(source["lora"], CatalogLoRA);
	        this.train = this.convertValues(source["train"], CatalogTrainBase);
	        this.face_swap = this.convertValues(source["face_swap"], CatalogFaceSwap);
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
	
	
	
	
	
	
	
	export class DiscoveredServer {
	    name: string;
	    host: string;
	    port: number;
	    ip_address: string;
	
	    static createFrom(source: any = {}) {
	        return new DiscoveredServer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.ip_address = source["ip_address"];
	    }
	}
	export class GPUInfo {
	    name?: string;
	    memory_total_mb?: number;
	    memory_used_mb?: number;
	    memory_free_mb?: number;
	    utilization_percent?: number;
	    available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GPUInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.memory_total_mb = source["memory_total_mb"];
	        this.memory_used_mb = source["memory_used_mb"];
	        this.memory_free_mb = source["memory_free_mb"];
	        this.utilization_percent = source["utilization_percent"];
	        this.available = source["available"];
	    }
	}
	export class HealthResult {
	    healthy: boolean;
	    latency_ms: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new HealthResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.healthy = source["healthy"];
	        this.latency_ms = source["latency_ms"];
	        this.error = source["error"];
	    }
	}
	export class InstallStatus {
	    key: string;
	    installed: boolean;
	    installing: boolean;
	    progress: string;
	    error?: string;
	    version?: string;
	
	    static createFrom(source: any = {}) {
	        return new InstallStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.installed = source["installed"];
	        this.installing = source["installing"];
	        this.progress = source["progress"];
	        this.error = source["error"];
	        this.version = source["version"];
	    }
	}
	export class LLMModelInfo {
	    name: string;
	    size?: string;
	
	    static createFrom(source: any = {}) {
	        return new LLMModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.size = source["size"];
	    }
	}
	export class ModelInfo {
	    name: string;
	    size: number;
	    extension?: string;
	
	    static createFrom(source: any = {}) {
	        return new ModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.size = source["size"];
	        this.extension = source["extension"];
	    }
	}
	export class Person {
	    name: string;
	    trigger: string;
	    gender: string;
	    base: string;
	    display_name?: string;
	    lora: string;
	    steps: number;
	    identity: boolean;
	    // Go type: time
	    created_at?: any;
	    mode?: string;
	    rounds: number;
	    // Go type: time
	    photos_at?: any;
	    previous: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Person(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.trigger = source["trigger"];
	        this.gender = source["gender"];
	        this.base = source["base"];
	        this.display_name = source["display_name"];
	        this.lora = source["lora"];
	        this.steps = source["steps"];
	        this.identity = source["identity"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.mode = source["mode"];
	        this.rounds = source["rounds"];
	        this.photos_at = this.convertValues(source["photos_at"], null);
	        this.previous = source["previous"];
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
	export class ProcessStatus {
	    name: string;
	    status: string;
	    pid?: number;
	    uptime?: string;
	    restarts: number;
	    category?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProcessStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.status = source["status"];
	        this.pid = source["pid"];
	        this.uptime = source["uptime"];
	        this.restarts = source["restarts"];
	        this.category = source["category"];
	    }
	}
	export class ServerModels {
	    sd_checkpoint?: string;
	    llm_running?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ServerModels(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sd_checkpoint = source["sd_checkpoint"];
	        this.llm_running = source["llm_running"];
	    }
	}
	export class ServerStatus {
	    processes: Record<string, ProcessStatus>;
	    health: Record<string, HealthResult>;
	    gpu: GPUInfo;
	    installs: Record<string, InstallStatus>;
	    models: ServerModels;
	
	    static createFrom(source: any = {}) {
	        return new ServerStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.processes = this.convertValues(source["processes"], ProcessStatus, true);
	        this.health = this.convertValues(source["health"], HealthResult, true);
	        this.gpu = this.convertValues(source["gpu"], GPUInfo);
	        this.installs = this.convertValues(source["installs"], InstallStatus, true);
	        this.models = this.convertValues(source["models"], ServerModels);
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
	export class TrainError {
	    code: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new TrainError(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.message = source["message"];
	    }
	}
	export class TrainProgress {
	    step: number;
	    steps: number;
	
	    static createFrom(source: any = {}) {
	        return new TrainProgress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.step = source["step"];
	        this.steps = source["steps"];
	    }
	}
	export class TrainJob {
	    id: string;
	    client: string;
	    client_ref: string;
	    name: string;
	    trigger: string;
	    gender: string;
	    base: string;
	    photos: number;
	    new_photos?: number;
	    mode?: string;
	    steps?: number;
	    status: string;
	    progress: TrainProgress;
	    error?: TrainError;
	    // Go type: time
	    created_at?: any;
	    // Go type: time
	    started_at?: any;
	    // Go type: time
	    finished_at?: any;
	
	    static createFrom(source: any = {}) {
	        return new TrainJob(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.client = source["client"];
	        this.client_ref = source["client_ref"];
	        this.name = source["name"];
	        this.trigger = source["trigger"];
	        this.gender = source["gender"];
	        this.base = source["base"];
	        this.photos = source["photos"];
	        this.new_photos = source["new_photos"];
	        this.mode = source["mode"];
	        this.steps = source["steps"];
	        this.status = source["status"];
	        this.progress = this.convertValues(source["progress"], TrainProgress);
	        this.error = this.convertValues(source["error"], TrainError);
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.started_at = this.convertValues(source["started_at"], null);
	        this.finished_at = this.convertValues(source["finished_at"], null);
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

export namespace settings {
	
	export class DownloadItem {
	    type: string;
	    filename: string;
	    url: string;
	    size_gb: number;
	    model: string;
	
	    static createFrom(source: any = {}) {
	        return new DownloadItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.filename = source["filename"];
	        this.url = source["url"];
	        this.size_gb = source["size_gb"];
	        this.model = source["model"];
	    }
	}
	export class DownloadPlan {
	    items: DownloadItem[];
	    total_gb: number;
	
	    static createFrom(source: any = {}) {
	        return new DownloadPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], DownloadItem);
	        this.total_gb = source["total_gb"];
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
	export class LLMChoice {
	    name: string;
	    size?: string;
	    size_gb?: number;
	    installed: boolean;
	    recommended: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LLMChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.size = source["size"];
	        this.size_gb = source["size_gb"];
	        this.installed = source["installed"];
	        this.recommended = source["recommended"];
	    }
	}
	export class LLMSetup {
	    needed: boolean;
	    generate: LLMChoice[];
	    vision: LLMChoice[];
	    generate_selected: string;
	    vision_selected: string;
	
	    static createFrom(source: any = {}) {
	        return new LLMSetup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.needed = source["needed"];
	        this.generate = this.convertValues(source["generate"], LLMChoice);
	        this.vision = this.convertValues(source["vision"], LLMChoice);
	        this.generate_selected = source["generate_selected"];
	        this.vision_selected = source["vision_selected"];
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
	export class PresetSync {
	    statuses: preset.PresetInstallStatus[];
	    added: number;
	
	    static createFrom(source: any = {}) {
	        return new PresetSync(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.statuses = this.convertValues(source["statuses"], preset.PresetInstallStatus);
	        this.added = source["added"];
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
	export class ServerCheck {
	    state: string;
	    url: string;
	    version?: string;
	    missing?: string[];
	    reason?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.url = source["url"];
	        this.version = source["version"];
	        this.missing = source["missing"];
	        this.reason = source["reason"];
	        this.error = source["error"];
	    }
	}

}

export namespace stylist {
	
	export class AspectChoice {
	    mode: string;
	    ids: string[];
	    text?: string;
	    text_ru?: string;
	
	    static createFrom(source: any = {}) {
	        return new AspectChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.ids = source["ids"];
	        this.text = source["text"];
	        this.text_ru = source["text_ru"];
	    }
	}
	export class Background {
	    id: string;
	    theme?: string;
	    name: string;
	    prompt: string;
	    prompt_ru?: string;
	    user?: boolean;
	    male?: boolean;
	    place: string;
	
	    static createFrom(source: any = {}) {
	        return new Background(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.theme = source["theme"];
	        this.name = source["name"];
	        this.prompt = source["prompt"];
	        this.prompt_ru = source["prompt_ru"];
	        this.user = source["user"];
	        this.male = source["male"];
	        this.place = source["place"];
	    }
	}
	export class Pose {
	    id: string;
	    name: string;
	    prompt: string;
	    framing: string;
	    places: string[];
	    themes?: string[];
	    orientation: string;
	    prompt_ru?: string;
	    user?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Pose(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.prompt = source["prompt"];
	        this.framing = source["framing"];
	        this.places = source["places"];
	        this.themes = source["themes"];
	        this.orientation = source["orientation"];
	        this.prompt_ru = source["prompt_ru"];
	        this.user = source["user"];
	    }
	}
	export class Item {
	    id: string;
	    theme?: string;
	    name: string;
	    prompt: string;
	    prompt_ru?: string;
	    user?: boolean;
	    male?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.theme = source["theme"];
	        this.name = source["name"];
	        this.prompt = source["prompt"];
	        this.prompt_ru = source["prompt_ru"];
	        this.user = source["user"];
	        this.male = source["male"];
	    }
	}
	export class Theme {
	    id: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new Theme(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class Base {
	    version: number;
	    themes: Theme[];
	    outfit: Item[];
	    hair: Item[];
	    makeup: Item[];
	    background: Background[];
	    pose: Pose[];
	
	    static createFrom(source: any = {}) {
	        return new Base(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.themes = this.convertValues(source["themes"], Theme);
	        this.outfit = this.convertValues(source["outfit"], Item);
	        this.hair = this.convertValues(source["hair"], Item);
	        this.makeup = this.convertValues(source["makeup"], Item);
	        this.background = this.convertValues(source["background"], Background);
	        this.pose = this.convertValues(source["pose"], Pose);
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
	
	export class PlanRequest {
	    person: string;
	    gender: string;
	    wish: string;
	    frames: number;
	    themes: string[];
	    aspects: Record<string, AspectChoice>;
	    garment: boolean;
	    seed: number;
	    locale?: string;
	    shots?: number;
	
	    static createFrom(source: any = {}) {
	        return new PlanRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.person = source["person"];
	        this.gender = source["gender"];
	        this.wish = source["wish"];
	        this.frames = source["frames"];
	        this.themes = source["themes"];
	        this.aspects = this.convertValues(source["aspects"], AspectChoice, true);
	        this.garment = source["garment"];
	        this.seed = source["seed"];
	        this.locale = source["locale"];
	        this.shots = source["shots"];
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
	
	export class Shot {
	    pose: string;
	    prompt: string;
	    prompt_ru?: string;
	    landscape: boolean;
	    framing?: string;
	    wear?: string;
	
	    static createFrom(source: any = {}) {
	        return new Shot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pose = source["pose"];
	        this.prompt = source["prompt"];
	        this.prompt_ru = source["prompt_ru"];
	        this.landscape = source["landscape"];
	        this.framing = source["framing"];
	        this.wear = source["wear"];
	    }
	}
	export class Series {
	    direction?: string;
	    direction_ru?: string;
	    outfit: string;
	    hair: string;
	    makeup: string;
	    background: string;
	    place: string;
	    outfit_ru?: string;
	    hair_ru?: string;
	    makeup_ru?: string;
	    background_ru?: string;
	    ru_ai?: string[];
	    shots: Shot[];
	    slot: number;
	
	    static createFrom(source: any = {}) {
	        return new Series(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.direction = source["direction"];
	        this.direction_ru = source["direction_ru"];
	        this.outfit = source["outfit"];
	        this.hair = source["hair"];
	        this.makeup = source["makeup"];
	        this.background = source["background"];
	        this.place = source["place"];
	        this.outfit_ru = source["outfit_ru"];
	        this.hair_ru = source["hair_ru"];
	        this.makeup_ru = source["makeup_ru"];
	        this.background_ru = source["background_ru"];
	        this.ru_ai = source["ru_ai"];
	        this.shots = this.convertValues(source["shots"], Shot);
	        this.slot = source["slot"];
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
	export class ShootOption {
	    profile?: string;
	    model?: string;
	    model_description?: string;
	    category?: string;
	    id: string;
	    name: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new ShootOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profile = source["profile"];
	        this.model = source["model"];
	        this.model_description = source["model_description"];
	        this.category = source["category"];
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	    }
	}
	
	export class SuggestRequest {
	    previous_concepts?: string[];
	    plan: PlanRequest;
	    target?: string;
	    garment_outfit?: string;
	    use_lora?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SuggestRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.previous_concepts = source["previous_concepts"];
	        this.plan = this.convertValues(source["plan"], PlanRequest);
	        this.target = source["target"];
	        this.garment_outfit = source["garment_outfit"];
	        this.use_lora = source["use_lora"];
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
	export class SuggestResult {
	    target_name: string;
	    target_model: string;
	    target_reason: string;
	    target_reason_ru?: string;
	    concept: string;
	    concept_ru?: string;
	    light_ru?: string;
	    focus_ru?: string;
	    light: string;
	    focus: string;
	    target: string;
	    series: Series[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new SuggestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.target_name = source["target_name"];
	        this.target_model = source["target_model"];
	        this.target_reason = source["target_reason"];
	        this.target_reason_ru = source["target_reason_ru"];
	        this.concept = source["concept"];
	        this.concept_ru = source["concept_ru"];
	        this.light_ru = source["light_ru"];
	        this.focus_ru = source["focus_ru"];
	        this.light = source["light"];
	        this.focus = source["focus"];
	        this.target = source["target"];
	        this.series = this.convertValues(source["series"], Series);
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
	
	export class UserPreset {
	    id: number;
	    aspect: string;
	    name: string;
	    prompt: string;
	    prompt_ru: string;
	    place: string;
	    framing: string;
	    places: string[];
	    orientation: string;
	
	    static createFrom(source: any = {}) {
	        return new UserPreset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.aspect = source["aspect"];
	        this.name = source["name"];
	        this.prompt = source["prompt"];
	        this.prompt_ru = source["prompt_ru"];
	        this.place = source["place"];
	        this.framing = source["framing"];
	        this.places = source["places"];
	        this.orientation = source["orientation"];
	    }
	}

}

export namespace stylisttrace {
	
	export class StorageStats {
	    path: string;
	    exists: boolean;
	    bytes: number;
	    frames: number;
	    active: number;
	    orphans: number;
	
	    static createFrom(source: any = {}) {
	        return new StorageStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.exists = source["exists"];
	        this.bytes = source["bytes"];
	        this.frames = source["frames"];
	        this.active = source["active"];
	        this.orphans = source["orphans"];
	    }
	}

}

