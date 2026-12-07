# Changelog

## [Unreleased]

### Added
- **Face swap without the person's LoRA, and people without a LoRA.** A person on the server can now have only a face (for the swap) and no LoRA: «Добавить без LoRA» on the «Люди» page creates the person, the face is added as before — «Добавить лицо» from a folder or «Лицо из набора»; such a person is marked «без LoRA» in the list, rename and delete work, and «Переобучить» gives them a LoRA later (the card's face and display name are kept). In «Генерация» and «Стилист» the person's LoRA and the face swap are separate: a new checkbox «Применять LoRA» (on by default) — unchecked, the model draws the frame without the person's LoRA and only the face is swapped at the end. Use it when the LoRA costs picture quality: on Moss the LoRA dragged the light, skin and fabric of its training photos into every generation. The person is picked once; the swap works on any supported model, also for a pipeline and for the source-photo variants. MCP: `person_lora: false` in `stylist_shoot` and `compound_generate`, `overrides.person.lora: false` in `generate`; `stylist_people` shows `identity` on the person and may have an empty `loras`. Needs imagecaster-server 2.1.3+ for people without a LoRA; with an older server the «Добавить без LoRA» button is disabled with a hint, everything else works. Found in review and fixed before the release: in the Stylist the «второй проход» face pass is turned off together with the LoRA (it is only needed for a LoRA; a pass without it redrew the face for nothing before the swap), and the errors got specific — a person without a LoRA is told to untick «Применять LoRA» instead of «обучена под…», a shoot that asks for the face swap of a person with no face is refused with a message instead of silently making a frame without the swap, and a person with several cards gets a supported model when none is chosen (before: the first card by name, which could be an unsupported one). MCP `stylist_shoot` refuses a person without a LoRA until `person_lora=false` — before, it shot without the LoRA silently while `person_lora` was still on
- **Moss in Post-Process.** Post-Process (and the MCP tools that use the post editor) can pick Moss next to Klein and Qwen — in Edit, Effect, Object, Repair, Look, recipes and the Stylist «Edit frame»: it keeps the face, pose, light and room of the source photo and changes only what the instruction asks (a live check on 2026-11-30: lingerie → dark blue sweater on a 1024×1536 portrait, the face, freckles, hair, chair and background stayed). It is slower than Klein — about 2 minutes per photo at 20 steps, CFG 3 — and needs the updated imagecaster-server (sd.cpp ≥ 2026-11-22, `moss_reference`) plus two files from Catalog: the Qwen3.5 vision projector `mmproj-qwen35-9b-F16.gguf` (0.9 GB, now a Moss module) and the `armV5-moss-edit-lora` LoRA (0.5 GB, added by the app by itself; the LoRA list holds your own LoRAs, at most 7 with Moss). Moss edits by instruction only: Remix «Keep face» stays on Klein, Qwen and Flux.3, and Moss is marked «unavailable» until both files are on the server; a Moss edit without the LoRA on the server fails with a clear message instead of redrawing the photo.

### Changed
- **One way to train a LoRA.** «Быстро / Полностью» and «Дообучить» are gone: a LoRA is always trained fully (2000 steps) in one run; new photos go into the set and the LoRA is retrained with the single «Переобучить» button («Вернуть прошлую» stays as the safety net). Three ways made it easy to end up with two different LoRAs of one person or with a half-trained one. The set card shows one state — «обучена», plus the number of new photos. Existing LoRAs are not touched
- CLAUDE.md trimmed from 54.8k to 30.3k characters (it exceeded the 40k context limit, so the tail never reached sessions). Dated feature records (2026-11-23…27) and full feature descriptions are replaced with one-line pointers to the existing docs/*.md and .claude/memory/facts.md; nothing is deleted from the docs. The only unrecoverable measurement (full-VAE live preview cost on Moss Q4) is kept in the pointer block.

### Fixed
- Generate: «Сгенерировать выбранные» from the saved ideas window now uses the picked person — their LoRA, and the face swap when its checkbox is on — like the regular «Сгенерировать» does; before, the batch sent the ideas without the person.
- Stylist automatic planning treats `highlights` as photographic lighting in series directions and pose prompts unless the text refers to hair. Hair highlighting and other identity changes remain rejected. Pose descriptions may refer to `the/her/his/their body` without being mistaken for a body-shape change. Shot validation errors show the matched text.

## [2.1.2] — 2026-12-02

### Changed
- Catalog downloads moved from Civitai to Hugging Face mirrors: `riMixPONYIllustrious_riMixV2` and the `HDR_Photography` LoRA started returning 401 (Civitai requires login for them), and `juggernautXL_ragnarokBy`, `ponyDiffusionV6XL_v6StartWithThisOne` went along so the catalog does not depend on Civitai. `epicrealismXL_pureFix` has no HF mirror and stays on Civitai. Needs imagecaster-server 2.1.2: its downloader now explains a 401/403 from Civitai instead of a bare «status 401».

## [2.1.1] — 2026-11-22

### Fixed
- Release tests are portable on Windows (path handling in the release test suite)

## [2.1.0] — 2026-11-21

### Added
- **People by name, pipelines with a person.** People page: a «Person name» field when training and a «Name» button on a ready LoRA (needs the updated sd-ai-server; one LoRA per model for a name, assigning a second one asks to move it). Generate «04 Person» and the Stylist pick a person by name — the LoRA for the style's model is added by itself (a name without a LoRA for that model is greyed out with the reason); «04 Person» also works for pipelines: every step gets the person's LoRA for the step's model, steps without one are listed, face swap runs once after the last step. Stylist: after the name pick «Model» — one of the person's LoRA models or «Pipeline «…»» (frames go through the whole pipeline at the usual frame size, 1024×1536 or 1536×1024, unless a pipeline step has its own resolution; try-on and face swap after the last step). MCP: `stylist_people` lists people by name with their LoRAs and pipelines, `stylist_shoot` takes `base` or `pipeline`, `generate` takes `overrides.person` by name, `compound_generate` takes `person` and `face_swap`, `people_train` takes `display_name`; old LoRA names still work.
- **People: Flux.1 dev training.** «Flux.1 dev» in the People model list (needs the updated sd-ai-server and one file from Catalog → For training: `flux1-dev-fp8.safetensors`, 17 GB). Trains at 512 px, about an hour for 2000 steps on 16 GB; the person then shows up in «04 Person» for Flux.1 styles and in MCP `stylist_shoot`. Before any training the server now also unloads an idle LLM from the GPU.
- **Stylist page** (next to Generate): a photoshoot of a trained person without an AI agent, laid out like Generate — settings on the right (01 Person, 02 Task, 03 Look), the plan and the frames on the left. Pick the person (people with a LoRA for Z-Image, Moss-Image, SDXL or Flux.2), describe what you want, the number of frames (1–24) and themes; on the Outfit/Hair/Makeup/Background/Poses tabs choose «Model decides», «Don't change» (not in the prompt) or «Choose» from 40 outfits, 25 hairstyles, 15 makeups, 30 backgrounds and 60 poses. «Make a plan» gives series of 4 frames as editable cards (redo a series, delete a series or a frame); ideas come from the configured generation AI, and without it — or when an idea mentions age, skin, ethnicity, face, body or hair colour — a random preset for the themes is used with a warning. Poses fit the background place (city, nature, beach, bed…), landscape poses shoot at 1536×1024; close-up and waist-up frames start with the framing and leave shoes and garment length out of the prompt, so they are not drawn full length. In Russian the cards show Russian text (preset names, or an AI translation marked «перевод ИИ»); a field edited in Russian is translated to English once before shooting, the English prompt is under «Промпт». A garment photo (1–2 items, WebP too) gets a «what is in the photo» line right under it, filled by the local vision model with the item names only (e.g. «a top and a skirt»; the item itself, its colour and fabric come from the photo) — «Shoot» waits until it is filled, close-up and waist-up poses are not picked with a garment (try-on squeezes the whole garment into the frame and the head comes out huge; a picked one gets a warning), and a frame where the garment was not put on is marked in the strip. Strip tiles show «N · status» in small print at the bottom of the picture. «Shoot» puts one queue job per frame (same as the MCP photoshoot); the person's face is swapped in automatically when the person has a face and the server can swap (otherwise a note says why). The appearance line is remembered per person. The Frames view shows progress, the latest frame large and a strip of this shoot; frames also go to the «Стилист» history folder. Local server only.
- **Post-processing: Face retouch and «Up to 4K».** A new «Face retouch» card right after Correction: under-eye shadows, teeth, eye whites, eye colour (or «as is»), face width ±10% and even light; everything is off by default, so the result is the same as before until you turn something on. The face is found by the server once per picture, only when the server is in the local network (otherwise the card says why and the photo is not sent); the retouch itself runs on this computer and shows in the preview like the other cards. Order: light and colour → face retouch → format, frame, caption. «Up to 4K on save» (Save card) enlarges to a long side of 3840 with ESRGAN on the server (a plain resize without it, marked in the message) as a queue job: progress is in the queue panel and the page stays usable; the export width and height are ignored then. Batch save gives every photo its own face points; recipes keep the retouch and the 4K flag.
- **Face swap for trained people** (needs sd-ai-server with the `face_swap` feature and the models from Catalog → Face swap; those insightface models are for non-commercial use only). People page: a «Face for swap: yes/no» badge and **Add face** — a folder of 5–50 photos, sent only to a local server. Generate: a **Swap face** checkbox in the person card (shown only for a person with a face and a server that can swap; off by default) — after the picture is generated the face is replaced with the person's face before it goes to History; a small face (under 60 px), a head turned more than 65° or a missing face keeps the original picture, and the queue job reports why. MCP `stylist_shoot` takes `face_swap: true` (off by default) as the last step of each frame; `stylist_shoot_status` reports `face_swap: done | off | skipped:<reason>`.
- History: **Move to…** in Select mode moves the selected photos to another history folder — same frame number, generation data and caption; the file and thumbnail move with it. A failed move leaves the photo where it was.
- The frame number (`#33190`) is shown in the History thumbnail tooltip and in the full-screen viewer from History and Gallery, so you can tell an AI agent exactly which frame to process («ретушь 33190») — MCP tools take it as `item`.
- **MCP photo editor: retouch.** New `editor_retouch` tool: on request («сделай ретушь») each photo or frame (one, `items` up to 12, stylist frames included) becomes an app queue job «Ретушь: … (N из M)». The job upscales to 4K (long side 3840; `size` 2x or off), then applies light/colour (`adjust`) and eye/teeth retouch; the frame is not redrawn, so the face never changes and any model or camera photo works (a tiled redraw at strength 0.25 was tried and dropped: Klein and Moss changed the face). The result is a new item next to the original; `editor_retouch_status` reports each job; a plain resize instead of ESRGAN is marked in `upscale`. The stylist offers retouch after a finished series. Local server only.
- MCP stylist photoshoot: when neither an outfit nor a garment photo is given, frames get simple casual clothes (an SDXL frame without any outfit came out nude).
- **MCP stylist photoshoot runs in the app queue.** `stylist_shoot` no longer draws the frames itself: it puts one queue job per frame into Imagecaster and replies with the job numbers. The queue panel shows each frame as «Стилист: <person>, <shot> (N из M)», the counter shows how many are left, Pause stops the series after the current frame, cancelling a running frame stops it on the server and the frame is not saved, Cancel all drops the rest. The new `stylist_shoot_status` tool reports each frame's status, its id in the «Стилист» session, `face_pass`, `garment` or the error. Frames run only while the app is open; queued frames start when it is launched. The app refuses a frame when the server is not in the local network. Frames of one series now always run in order (the queue used to order jobs created in the same second arbitrarily).
- People: Pause and Resume for training (resumes from the last save, made every 250 steps; a server restart pauses training instead of losing it) and Rename for a trained person. Needs sd-ai-server with training pause.
- **Try-on by photo.** In Edit → Try-on the garment photo now goes to the edit model as a second picture together with the description (it used to be dropped, so only the text description reached the model and material, pattern and colour came out approximate). The MCP `edit` tool gets the same through `reference_image_path`, and `stylist_try` and the `stylist_shoot` photoshoot take a garment photo in the new `garment_path` (the photoshoot puts the garment on every frame with a Klein edit before the face pass; each frame reports `garment`: `done` or `skipped:<reason>`). The tool descriptions now say: with a garment photo colour, pattern and fabric must not be described in text (the text fights the photo), but the STRUCTURE of a set should be ("a two-piece set: a separate top and separate bottoms") — without it Klein merges a top-and-bottom set into one garment; the garment photo is best taken ON a person. Needs sd-ai-server with `ref_image`; an older server ignores the photo, so only the text reaches the model and the result is no better than before.
- **MCP stylist photoshoot can redraw the face with a second pass** (off by default, `face_pass: true` to enable). After each frame the face is located by its landmarks, cropped, re-rendered by img2img with the same prompt and person LoRA, checked against the original face position and blended back with a feathered edge. An A/B on 2026-11-18 showed the pass does not improve likeness on the current person LoRAs — it only smooths the skin — so it now defaults to off; frames are marked `face_pass`: `done`, `off` or `skipped:<reason>`, an interrupted run returns the frames saved so far with `interrupted: true`.

### Changed
- History images and thumbnails are saved readable by the owner's group (0640, were 0600), and new session folders are group-writable with the group inherited (setgid, 0770): imagecaster-mcp running under another user of the same group can read app images and add its own. Images saved before this stay owner-only until their permissions are changed by hand.
- MCP stylist photoshoot (`stylist_shoot`) frames are generated at 1024×1536 instead of 832×1216; the new `orientation: landscape` gives 1536×1024 for lying poses and wide compositions.
- The stylist photoshoot prompt tail asks for a candid photo with honest imperfections (was a fashion-photo tail); Moss and Z-Image drift the face toward older and heavier without it.
- The `stylist_shoot` tool description now tells agents to put in `appearance` only what the person LoRA cannot know (build, height, tattoos) and never age, skin tone or hair — prompt tokens for those distort the face (age ages it, skin tokens recolour it, "bald" bloats the forehead).

## [2.0.1] — 2026-11-16

### Fixed
- **Generate no longer waits for the AI prompt.** With a changed description the app first asked the AI for a prompt and only then put the image into the queue. While the server was busy with another image the AI request waited behind it, so prompts reached the queue late, or failed after two minutes with "context deadline exceeded". Now the prompt is written by the AI as the first step of the queue job: the button returns at once, several styles can be queued in a row, and the ready prompt appears in the prompt fields when the job finishes. The same AI request within one app run is reused instead of asked again. Descriptions longer than 4000 characters still go the old way.
- The folder with the queue's AI answers (`data/queue-llm`) is readable by the owner's group, so `wails build` no longer fails with "permission denied" on it; the answer files stay private.

## [2.0.0] — 2026-11-16

Imagecaster now runs only through Imagecaster Server 2.0, which generates with stable-diffusion.cpp and runs text models on llama.cpp — no Python, Forge or Ollama. Update the server together with the app.

### Added
- **Model versions per video memory**: the catalog offers several versions of a model (GGUF quantizations such as Q4_K, Q8_0, BF16); the largest that fits the server's GPU is preselected, the others are marked as not fitting. A version already on the server is recognised by its own file name and works without downloading; the "On the server" row lists them, extra versions can be deleted there.
- **Fast mode**: the "Fast" button next to Generate (and the setting) turns on the sd.cpp step cache for slow models — Moss and Chroma (dbcache), Qwen-Image and Flux.1 (easycache). Moss goes from about 68 to 28 s per image, Qwen-Image from 30 to 16 s. Fine detail may suffer on complex scenes at large sizes, so it is off by default. Not offered for SDXL, SD 1.5 and Pony.
- **New models in the catalog**: Flux.3 Klein, FLUX.2 Klein 4B, Krea-2 Turbo, Qwen-Image 2.1 (also for Edit, with its own effects), Chroma1-HD, Anima aesthetic and turbo, HiDream-O1 dev (bf16); Z-Image and Flux.1 dev from split files. Multi-file models download all their parts; "Download all for presets" fetches every file the default presets need.
- **Gallery page**: every history image with filters by group, period, model, style or pipeline, type, shape and prompt.
- **Catalog page** of its own under Styles, with tabs and filters; a progress bar in the row while a model, LoRA or LLM downloads.
- **Styles and Workflows as filterable tables** with source, model and group badges; select-all covers only the filtered rows, delete asks with the list of names.
- **Presets follow models**: presets arrive when their model is installed; presets without their model or LoRA are hidden ("Show presets without models" shows them).
- **Generations are server jobs**: closing the app no longer cancels a generation, and after a restart the queue continues where it stopped. The queue shows only current work: finished jobs disappear, failed ones can be retried.
- **Startup window** "What it is / What's new" with a model check and download; it reopens on a new version or when the server has no models.
- **AI assistant model choice on first start**.
- **Journal keeps history**, downloads write their progress to it.
- Own look ("darkroom and film"), own window frame and title bar (native buttons on macOS), one viewer for fresh and history images, compact collapsible menu.

### Changed
- **The app works only through Imagecaster Server**; direct Forge, Ollama, LM Studio and llama.cpp connections are gone, settings keep one server address. On start the app checks the server and, if it is missing or outdated, shows a window that names the reason, searches the network and links to the install guide; library and history keep working meanwhile.
- **Text models run only on llama.cpp** through the server (Ollama is no longer used).
- Sampler, scheduler and upscaler names are sd.cpp names; old Forge names in styles and settings are migrated once.
- Generate page rebuilt in the Post-Processing style: the image takes the wide left column, the controls live in a numbered accordion on the right; the Generate button stays visible, the result zooms and frames like in Post-Process and keeps only Upscale ×2 and Send to post-process.
- Post-Processing is easier to understand: every section has a one-line description, Remix has a collapsed "More options" block, Edit, Effect and Remix share one "Model and LoRA" block; the page is tighter; the bottom panel (History / Logs / Queue) has one close button in the footer tab bar.
- Buttons, fields and catalog rows share one look; font sizes and spacing come from one scale; a visible keyboard focus.
- Settings: a Prompts tab; the preview mode is gone; the GPU layers field is gone; model families live in code, not in settings. Old direct-connection settings move to the server address automatically.
- AI answers follow the interface language (they were always Russian).
- Linux builds use WebKitGTK 4.1.
- README and docs (EN/RU) describe the current stack, with screenshots.

### Removed
- **Moss from Edit, Effect and Preserve face**: sd.cpp cannot edit photos with it; Klein does this work. Text-to-image with Moss stays.
- About 15 old image models (chilloutmix, cyberrealistic, zavychromaxl, Stable Yogi and Illustrious models and others) and the Moss Edit LoRA left the catalog; LLM lists are rebuilt by GPU size.

### Fixed
- Real step counter in the progress; inscriptions in quotes are kept as written.
- Model downloads go through the app instead of the window ("Connection lost").
- Cancelling a queued job no longer hangs the generation; results are matched by history id; errors are visible.
- Photo MCP tools refuse non-local servers; removing a queue job keeps its answers.
- Status messages can be closed everywhere, success messages close by themselves.

## [1.5.0] — 2026-11-11

### Added
- **Effects tab in Styles**: Styles now has three tabs — Styles, Effects, Workflows. Effect presets (the post-process groups) moved out of the style list into their own tab, with a type filter that shows only effect groups. A new preset created on the Effects tab starts as an effect. Select all, export and delete work on the current tab only.
- **Model choice for Post-Process effects**: a collapsed "Model" block in the Effects card switches between Klein (default, as before) and Moss, each with its own LoRA list. Moss follows the strength slider the same way as Klein but takes about 20–60 s per photo instead of 6–10 s. Batch apply uses the same choice. Recipes and auto-style stay on Klein.
- **Model choice for Post-Process Edit**: Edit gets a Moss (default, as before) / Klein switch. Klein edits in about 10 s instead of 30–90 s and keeps the photo size; each model has its own LoRA list (your saved LoRAs stay with Moss), and the Style list shows only presets of the chosen model. Batch edit and Quality mode use the chosen model. AI-agent tools (MCP) still edit with Moss.

## [1.4.1] — 2026-11-08

### Fixed
- **Try-on described only one garment of an outfit.** "Describe item" on a photo with a blouse and a skirt (or a jacket, t-shirt and trousers) described just one of them, so the edit changed only that piece. Now every visible garment, shoes included, is described; the person, the background and accessories (bags, jewelry, glasses, watches, phones) are still left out. If you saved your own garment prompt in Settings, it is used as before.

## [1.4.0] — 2026-11-08

### Added
- **Format, frame and caption in Post-Process**: a new section crops to 1:1, 4:5, 3:4, 9:16, 16:9 or 3:2 (with a crop-position slider) or fits the whole photo with blurred, white or black margins; adds a white, black or Polaroid frame; writes a caption (top, bottom or centre, S/M/L, Cyrillic supported, readable on any background; on a Polaroid it goes on the bottom margin). Applied on save, including batch save; the preview shows the result. Width and height apply to the photo itself, the frame is added on top. No neural network involved — people stay untouched.
- **Photo editor for AI agents** (`editor_describe`, `editor_apply`, MCP prompt `photo_editor`): the agent decides, the tools execute. `editor_describe` gives a local-vision description plus measurements (exposure, colour cast, contrast, saturation, auto-levels suggestion, face position) and the list of usable effects; `editor_apply` applies exact adjustment numbers, format/frame/caption (crop can keep the face in frame) and optionally one effect, saving the result to the app session "Фоторедактор" or to the source photo's session. Same LAN-only rule as the stylist; answers contain no images or paths.
- **Batch Remix and Edit**: with several photos in Post-Process, Remix and Edit get "Apply to all photos" — one queue job per photo, one undoable batch step. "Describe photo" describes the open photo and its text applies to all.
- **39 new effects**: new groups Weather (fog, autumn leaves, after rain), Prints (polka dots, stripes, floral, leopard, camouflage — applied to the garment under the mask), Hair (wet, glossy, volume, sleek straight, curls) and Background (studio, blurred, city street, beach); plus patent leather, cashmere, crochet, quilted puffer, organza, sun tan, freckles, window light, dappled light, dual neon, sunset silhouette, spotlight, Cinestill 800T, Lomo, Velvia, pop art, charcoal, flat vector, stained glass, mosaic, double exposure and HDR. Ten more materials (cotton, linen, tweed, corduroy, suede, chiffon, tulle, fleece, shearling, metallic).
- **Material effects change only the masked garment** and keep its colour ("Keep colour", on by default).
- **Release archives include `imagecaster-mcp`** (next to the app on Linux and Windows, inside `imagecaster.app/Contents/MacOS/` on macOS, so it finds the same `data` folder).

### Changed
- **Effect groups are a drop-down** instead of a long list.
- **Viewer**: Remix and Edit buttons removed from the history viewer; My Images opens the same viewer with "To Post-Process"; the per-card buttons in My Images are gone — select and send to Post-Process instead.
- **README**: "Why, and how it differs" section with a comparison table.

### Known limits
- New effects were checked on one generated photo and one seed; prints need the mask (without it the print may land on the wrong garment). Rain, snow, frost, plaid, blush, infrared, clay, tilt-shift, long exposure and motion blur were dropped because the model did not render them reliably.
- The photo editor was tested on stubs only, not yet with a live MCP client; its measurement thresholds are rough guides.

## [1.3.0] — 2026-11-06

### Added
- **Batch mode in Post-Process**: send several photos (from the File Browser or with "Select" in the session panel) and Effect, Recipes and "Describe the look" apply to every photo step by step through the queue. Undo rolls the whole batch back; export saves all photos at once under their original names without overwriting. Edit, Remix, Object and Repair stay single-photo. The old "Pipeline" section is gone.
- **Effect mask**: in the Effect section, "Select area" lets you paint where the effect goes; the effect is applied only inside the painted area with a soft edge of a few pixels. The mask survives applying the effect and is cleared when another photo is opened. Not available in batch mode.
- **My Images sorting**: by date or name, ascending or descending (newest first by default, remembered); folders always come first and show their date.
- **Stylist**: rules ship as the MCP prompt `stylist`; photos can come from the app history (`item`, or a whole session folder for `stylist_describe`); retouch of under-eye shadows, teeth, eye whites, eye colour, light and face width (±10 %); skin tone report and `skin_tone` / `skin_lightness` on request.

### Changed
- **sd-mcp is now imagecaster-mcp**; `IMAGECASTER_MCP_*` variables, the old `SD_MCP_*` are still read.
- **Stylist face protection**: the skin now comes from the Klein edit, and only eyes, nose and lips are pasted from the original in the edit's tone — old strands, thin hairs and under-eye circles no longer come back. A variant is regenerated up to 3 times when the face does not match, the background changed, or the face texture looks like another person; otherwise the answer says what went wrong.
- **Post-Process right panel is compact**: sections are one panel without card frames; still one section open at a time.
- **Effects are hidden on Generate** and shown on the Presets page with readable names ("Effects: Materials" etc.).

### Fixed
- The queue panel lost the oldest pending and even the running job when more than 100 jobs existed; it now lists every active job plus the 100 newest finished.

### Known limits
- The stylist's "another person" texture threshold is tuned on few samples; the background check is skipped on close-ups and with glasses. In the worst case one stylist call takes about 6 minutes.

## [1.2.1] — 2026-11-05

### Fixed
- The 1.2.0 release did not build for Windows and macOS: a stylist test cleared the proxy variable it had just set, because Windows treats `HTTP_PROXY` and `http_proxy` as the same variable. Only the test changed; the app is the same as 1.2.0.

## [1.2.0] — 2026-11-05

### Added
- **Repair section in Post-Process**: paint over scratches and dust and Klein fixes only the painted area at the photo's native resolution; everything outside the mask stays untouched. The Photo Restore effect is renamed to Enhance Quality.
- **sd-mcp writes to the app**: results of AI-agent tools appear in the app session "ИИ-агент", stylist variants in "Стилист". The app picks them up within about 2 s without switching the active session. sd-mcp must run as the app's OS user.
- **Stylist for AI agents** (`stylist_describe`, `stylist_try`): try a hairstyle, hair colour, clothing, headwear, glasses or makeup on a photo. Each variant is one flux-2-klein edit of the original photo (10–30 s) that keeps the pose and head angle. The photo is described only by a local vision model and never leaves the LAN; answers contain no images or paths. `SD_MCP_NO_IMAGE_BYTES=1` stops other sd-mcp tools returning image bytes.
- **Face protection in the stylist**: after the edit, eyes, nose and mouth are pasted back from the original photo using face landmarks, so the face does not drift into another person; makeup is carried over as colour only. If the edited face does not match the original pose, the variant is kept unprotected and the answer says so. With glasses the face is not pasted.

### Fixed
- A long "look" prompt no longer widens the Post-Process controls; error and "interrupted" messages can be closed.

### Known limits
- A strand of the old hair lying across the face can partly stay after a hairstyle change, most visibly near the eye.

## [1.1.1] — 2026-11-04

### Changed
- **Live preview over the photo in Post-Process**: while Edit, Remix, Object, an effect, a recipe or "Describe the look" is generating, the SD preview covers the main image (as on Generate) with percent, step and time left at the bottom; a spinner is shown until the first preview arrives. The small previews in the right panel are gone; the progress line and Interrupt button stay.

### Fixed
- **Klein effects barely applied on large photos.** Klein is tuned for about 1 megapixel; at 2048 px an effect such as Lace or Satin was almost invisible. Effects and "Describe the look" now run at ~1 MP and the result is upscaled back to the previous size with the neural upscaler (falls back to plain resize if it is unavailable).
- Small photos no longer get their proportions slightly skewed before a Klein effect (double rounding).
- Time left was never shown during generation anywhere in the app.

## [1.1.0] — 2026-11-04

### Added
- **Post-Process editor**: one workspace for a photo — before/after split preview with zoom and pan, layer undo/redo (15 steps, Ctrl+Z / Ctrl+Shift+Z / Ctrl+Y), and an accordion of sections on the right: Effect, Edit, Remix, Object, Correction, Recipes. Export goes through the Save As dialog. The former Remix and Export pages live here now; dropping a photo on Generate, the File Browser and the image viewer open it in Post-Process.
- **Effects**: 51 Klein effects grouped by family — Basic, Materials, Skin, Light, Film and the new **Transform** group (Realism, Photo Restore, Colorize, 3D Animation, Cartoon, Anime, Watercolor, Pencil Sketch, Oil Painting, Pixel Art). All of them ship with the app and are available right after install; each effect sets its own default strength. The face is preserved.
- **Correction**: Photoshop-style adjustments (levels, brightness/contrast, saturation, temperature, RGB balance, sharpen, vignette) with a live preview, plus Auto levels and Auto WB. Adjustments stay parameters and survive re-applying effects.
- **Auto-style and recipes**: Auto-style describes the photo with the vision model and compiles an effect + correction recipe; "Describe the look" turns your own words into a recipe or applies them directly through Klein. Recipes are saved and re-applied in one click.
- **Folder conveyor**: select photos in the File Browser and run the chosen effect + correction over all of them with auto-export to a folder.
- **Object section**: remove or replace an object by painting a mask; the result is composited back into the full-size photo.
- **Virtual try-on in Edit**: load a garment photo next to your photo and the model puts it on; no instruction needed.
- **Ideas batch on Generate**: select saved ideas and generate N images per idea through the queue with the style chosen on the page; progress, stop, failed ideas skipped.
- **History shows the prompt** and generation parameters of each image.

### Changed
- Sidebar regrouped into Create / Refine / View / Library / Setup; UI texts localized, "preset" is called "style" in the Russian UI, clearer save buttons.
- Image size limit raised to **128 MB** everywhere (one limit for the whole app). A 3 MB photo grows to ~27 MB after lossless steps and used to be rejected by the next step.
- Klein img2img sizes are aligned to 16 px; small photos are upscaled to 1024 px on the long side before a Klein effect, so restoring small photos no longer invents a different face.
- Bundled styles and effects are added to existing installs on update; styles you deleted are not brought back and your own styles with the same name are kept.

### Removed
- Compare page.

### Fixed
- Every app start deleted and re-created all bundled styles and deleted empty categories (a migration ran on each start); it now runs once.
- History items lost their prompt, sampler, steps and seed.
- The history folder switcher sometimes showed a different folder than the one whose images were listed; it is now styled like the other dropdowns.
- Klein effects failed on photos whose size was not a multiple of 16.
- Post-Process: decompression-bomb images are rejected before decoding; export never overwrites an existing file.
- Modals no longer close on an overlay click; an empty folder no longer breaks the File Browser.

## [1.0.1] — 2026-11-02

### Added
- **Bundled moss preset family for fresh installs**: 14 photo-realistic presets (Portrait, Fashion, Cinematic, Architecture, Food, Landscape, Product, Wildlife, Street, Golden Hour, Night City, Studio Portrait, B&W Film, Photo Realism) with clean prose prompts and stock sampler settings (Euler/Simple, 50 steps, CFG 3, no loras) — a fresh install now has moss styles in Generate and a non-empty style selector in Edit right after downloading the checkpoint from the catalog. Existing databases are untouched (seeding only applies when no bundled rows exist). The project is also listed in the Wails and music-production awesome lists (PRs pending merge), and GitHub topics were set for both Imagecaster and Partscaster.

## [1.0.0] — 2026-10-31

### Project
- **Renamed from SD Studio to Imagecaster** — the name now says what the tool does: it casts images from your words. Repository is [Zazza/imagecaster](https://github.com/Zazza/imagecaster) (GitHub redirects the old `sd-ai` URLs), the Go module path, binary (`imagecaster`) and all docs follow; the [sd-ai-server](https://github.com/Zazza/sd-ai-server) companion keeps its name.

### Added
- **Edit mode (instruction-based image editing)**: new `EditImage` binding runs a true reference edit on the fixed `moss_image_sft_bf16` model. The Forge Neo `moss_do_reference` option (`Moss-Image-Edit`) makes the backend inject the source image's latent into attention (reference KV at timestep zero), so the model changes what the instruction asks for and keeps the person, face, pose and scene — verified live on a 1360×2048 photo (pants→skirt applied, face untouched), and Russian instructions work natively (Qwen text encoder). The reference option is enabled right before the request and reset after it (a failed reset flags the result with `edit_reference_reset_failed`; a startup goroutine also resets it). The prompt is built as `<lora:Moss_Edit_LoRA:1.0>[style LoRAs][user LoRAs][style tags] Change only {instruction}. Keep the person, face, pose, background and composition unchanged, and keep the original lighting and color palette so the new clothing matches the photo` — the palette clause is a live-verified upgrade (a same-seed A/B moved the new garment's color/lighting match from 5/10 ("pasted on", flat light) to 8/10 (folds, window highlight, scene-consistent light)). with fixed sampler settings (Euler/Simple, 30 steps, CFG 4.0, denoise 1.0 — the reference engine reconstructs from the source instead of redrawing freely), dimensions aligned to /16 capped at 2048, kids-mode filtering and angle-tag/`<lora:`-prefix stripping on the instruction. The result lands in the session history with an "Edit: …" label; the effective prompt is shown under the result; the instruction persists via `edit_instruction`. New "Edit" page: drop/paste/last-generated source, instruction, optional seed, style selector, LoRA panel, quality checkbox, live SD progress with interrupt, download / regenerate / "edit the result" actions.
- **Edit mode joins the last-image flow**: selecting a history item works as an Edit source (auto-load on mount and on `session:selected`, like Remix), and the fullscreen viewer gets an **Edit** action next to Remix; footer viewer actions share one activate-and-navigate helper (also fixes export not highlighting the active grid item).
- **Style presets in Edit mode**: the Edit page gets a style selector listing the library's moss presets, with **"No style (model only)"** as the default. By default a selected style contributes **only its LoRAs** (shown as badges, merged with extra LoRAs from the panel, total capped at 8) — style prompt tags would restyle the whole photo, so they are opt-in via the "Apply style tags" checkbox (persisted). Distillation LoRAs (DMD) are skipped from the style contribution: a live same-seed A/B showed they degrade edit quality (4/10 vs 6/10 — waxy skin, erased fabric texture) because they are trained for 8-step CFG 1 sampling while the edit contract runs 30 steps CFG 4. The session meta records the preset id.
- **Edit mode LoRA stack**: up to 8 user LoRAs appended after the built-in edit tag; weights clamped 0–2 (NaN/Inf → 0.6), names containing `<`, `>`, `:` or control characters rejected, collapsible LoRA panel with lazy server list + datalist, persisted as `edit_loras`.
- **Edit mode quality output**: `output_mode: "quality"` (requires `resolution_id`) runs the quality chain after the edit — the reference option is reset first so the redenoise runs in normal moss mode, then the image is upscaled into the resolution box (aligned /16, capped 2048) and redenoised at 0.35; skip flags surface as warnings and the session meta records the base → upscale → redenoise chain.

### Changed
- **Forge additional modules are now managed by the app (local Forge patch removed)**: switching the SD model sends a single atomic `POST /sdapi/v1/options` carrying both `sd_model_checkpoint` and `forge_additional_modules` (new `sd.Client.SetModelWithModules`), via a single `Service.setModel` helper used by every model switch. Models matching "moss" get the fixed text-encoder + VAE module pair; everything else resets the list to empty — the hand-patched `modules_forge/main_entry.py` on the Forge Neo backend is no longer needed and has been reverted to stock (verified live: z-image → flux → moss → z-image swaps and the moss suite pass without the patch). A failed model/module switch now fails the generation instead of only logging a warning.

### Fixed
- **Neural upscale in quality mode silently degraded to CatmullRom**: `sd.Client.UpscaleImage` posted to `/sdapi/v1/extra-single-img`, an alias that 404s on the Forge Neo backend. The endpoint is now `/sdapi/v1/extra-single-image`, and the quality upscaler is resolved from the backend's upscaler list (prefers `R-ESRGAN 4x+`, falls back to `ESRGAN` on Forge Neo, whose list is None/Lanczos/Nearest/ESRGAN; resize fallback preserved). `UpscaleImage` also gained a status check and a response size limit.

## [0.9.8] — 2026-10-12

### Fixed
- **Memory guard now checks free VRAM for all models, not just the heavy white-list**: the pre-generation ollama unload only triggered for models from `heavy_models` (flux, z-image, …) before even looking at actual VRAM, so an SDXL-class checkpoint (~7 GB) sharing a 16 GB card with a warm 14B LLM was never relieved (incident 2026-10-12, riMix + ollama); free VRAM/RAM is now checked for every model — 8 GiB VRAM headroom for regular models, 12 GiB for the heavy list.

### Added
- **Image viewer: collapsible info panel + zoom**: the bottom metadata/generation-chain panel no longer covers the image — it is collapsed by default and toggled by an "ℹ" button (Remix/Export/Delete stay available without expanding, in a compact row). New zoom controls (`[−] [Fit|NN%] [+]`): fit-to-window by default (as before), 30/50/100% presets via the indicator, ±10% steps (10–500%), double-click toggles fit/100%, Ctrl+wheel zooms; when the image overflows the window it can be dragged (grab cursor, edges stay clamped to the window, bar-aware). Switching images resets to fit; zoom clamps and fit-percentage react to window resize.
- **Generation metadata in the session history**: every image in the footer history now remembers what created it — the model, LoRAs, the preset or pipeline name (Custom-mode runs show as "Custom"), and for multi-step pipelines the full per-step chain (preset, model, denoise, LoRAs; quality mode shows its base → upscale → detail chain with skipped steps omitted). Stored as a single `session_items.meta` JSON column (migration V28; old items simply have none). The model is taken from the generation context with the SD response's `sd_model_name` as fallback; oversized metadata degrades (drops LoRAs, then the chain) instead of failing. UI: thumbnail tooltip in the footer (label/model/seed/step count) plus a step-count badge, and a "Generation chain" panel in the image viewer; entries without metadata degrade to the existing fields. No new bindings — the metadata travels through the existing `GetSessionItems`.
- **Custom mode (pipeline constructor) on the Generate page**: a third generation mode (Style | Pipeline | Custom) where a multi-step pipeline is assembled inline instead of being pre-built on the Pipelines page — each step picks a preset, a denoising strength (0.05–1, steps 2+; 0 is rejected rather than silently coerced to the 0.5 default) and its own LoRA set (untouched = inherit the step preset's LoRAs, editable with the same LoRA UI as the overrides panel, "disable all" supported), up to 8 steps. The Seed field is available in Custom mode and is applied to every step, so the intended workflow is: fix the seed, then iterate on the presets/denoise of the second and later steps until the result is right. Generation goes through the existing compound engine (queue, progress, hires on the last step, interrupt all work), including batch (`seed + i`, clamped to MAX_SAFE_INTEGER on both Generate and From Image). The assembled configuration can be saved as a regular pipeline ("Save as pipeline" with name/description) — per-step LoRAs are persisted via a new `compound_preset_steps.loras` column (empty = inherit, `[]` = off; the Pipelines editor and duplicate preserve them, and they apply in all compound entry points: Generate, From Image, Test), and are included in export/import (invalid/oversized LoRA payloads are dropped on import). The editor state persists between launches (`gen_custom_steps`); untouched steps re-sync their LoRA rows from the current preset on restore (library changes don't leave stale rows). `"custom"` never leaks into From Image via shared state (sanitized to `"preset"`). Removed the now-dead "Using multi-step workflows?" toggle link.

## [0.9.7] — 2026-10-09

### Added
- **Quality mode in From Image (Remix)**: a "Quality mode" checkbox (visible for preset + img2img with a resolution selected) runs a 3-step pipeline instead of stretching the source image to the target size: img2img at the source's native size (downscale-only fit into the chosen resolution box, never upscaled) → ESRGAN neural upscale (R-ESRGAN 4x+, Catmull-Rom fallback) into the box preserving the source aspect ratio → a detail img2img pass at denoise 0.35. If the upscale or the detail pass fails, the last good image is returned with a visible notice ("Upscale skipped…"/"Detail pass skipped…"). Validation rejects quality mode outside preset+img2img or without a resolution (enqueue + entry + MCP). The mode works in batch too (3 SD operations per image), persists per page (`fi_quality_mode`), and is exposed to MCP via `from_image` props `quality`/`resolution_id`.

### Fixed
- **Hires profile is now applied in From Image Pipeline mode**: the compound (pipeline) path on From Image ignored the selected hires profile — the last step's image is now upscaled + re-denoised via the profile (same manual hires mechanism as the Generate page pipelines), including single-step pipelines; on hires failure (or when no profile is selected) the last good image is returned with its metadata (session item info / job result info) preserved.
- **Fields no longer vanish when the gen-mode toggle is on "Pipeline"**: on From Image, the Seed field and the "Quality mode" checkbox used to disappear entirely in Pipeline mode (looking like the feature doesn't exist — the choice is also persisted between launches). They now stay visible but dimmed and disabled with an "Available in Style mode only" hint; the 3-operations hint only shows when the checkbox is actually usable. Regression-tested (6 vitest cases).
- **Huge results are no longer silently dropped from the session**: `AddToSession` re-encodes images over the 50 MB base64 cap to JPEG (Q95) instead of quietly discarding them — reachable via quality mode at 4K resolutions; a failed re-encode now logs a warning before dropping.

## [0.9.6] — 2026-10-08

### Added
- **Window icon**: the title-bar/taskbar window icon now uses the app logo (a dedicated 256×256 PNG embedded via `go:embed` and wired into the Wails Linux options — the 1024px packaging icon stays for builds/installers).
- **Local builds stamp their version**: `make build` passes `-ldflags "-X main.version=$(git describe --tags --abbrev=0)"`, so a locally built binary shows the real version (e.g. v0.9.5) instead of "vdev"; CI releases already stamped it.
- **Resolution picker in From Image (Remix)**: the params block (next to Denoising/Seed) now has a `ResolutionSelector` with a leading "Match original" option — `null` keeps the current behavior (backend stores the original size), picking a resolution sends `resolution_id` in `EnqueueFromImage` params (backend fits the original into the chosen resolution preserving aspect ratio, upscaling included). The choice is page-local and is not persisted.

### Changed
- **Safer destructive buttons**:
  - Queue "Cancel All" now requires a second click ("Cancel?" confirm state, resets after 3 s), same as "Clear Done".
  - Queue footer buttons got a stable `min-width` (wider for the morphing clear button) plus `white-space: nowrap`, so the "…→ confirm?" text morph no longer changes button size or shifts neighbors.
  - Session "Delete History" in the footer shows a native `window.confirm()` dialog ("Delete the session and all its files? This action cannot be undone.") after the inline two-click confirm, before files are removed; the button width is also fixed.
  - New i18n keys in both RU and EN: `fi.resolution_original`, `queue.confirm_cancel`, `footer.confirm_delete_dialog`.

## [0.9.5] — 2026-10-07

### Fixed
- **Forge memory-manager crashes no longer kill generations**: Forge (Neo) nulls the weakref of a torn-down lazy model object while it stays in the loaded list, so the next garbage-collection pass crashes with a 500 — `TypeError: 'NoneType' object is not callable` or `AttributeError: 'NoneType' object has no attribute 'model_size'/'model'` — and every blind retry hits the same nail (typically on img2img steps of pipelines that switch checkpoints). The SD client now detects the whole `NoneType` family in SD error responses, recovers the server state (unload checkpoint → re-select the current checkpoint, forcing a clean reload) and replays the request once — covering txt2img, img2img and every pipeline step. The local Forge install is also patched at the root: a `_safe_real_model` helper on every direct call site, `is_dead` treats finalized objects as dead, and the size helpers return 0 for a missing model, so the broken object can never crash the GC again (patches are reinstall-on-upgrade, tracked in the project memory).

## [0.9.3] — 2026-10-06

### Changed
- **Searchable style picker in the pipeline editor**: the per-step preset `<select>` on the Pipelines page (300+ entries in one flat list) is replaced by a reusable `SearchableSelect` combobox — type to filter by preset name or style type (hint on the right), full keyboard navigation (arrows + Enter, Esc cancels and restores the chosen label, ✕ clears the step back to "no style"). Pure Vue, no dependencies; other selects are untouched.
