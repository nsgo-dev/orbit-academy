# Credits

Every image, animation, music track and sound effect in `resources/`, and `assets/Icon.png`, was generated for 星环学院 Orbit Academy through EveryAPI and post-processed with ImageMagick 7 and ffmpeg. Nothing is taken from an existing game or franchise. This file records, per file, the model, the exact prompt, the reference images and the post-processing.

Reference images, kept in the asset workspace and not in the repository: `ref.png` is the approved concept screenshot `n4_academy` ("magic academy fantasy"); `hero_preview.png` is the approved heroine design sheet (the characters section calls it `hero.png`). Paths of the form `work/<area>/keep/...` and `tools/...` name that out-of-repository workspace, which keeps the raw stills, videos, prompts and pipeline scripts for redoing an asset.

## Static art (weapons, pickups, decorations, effects, ground, title, icon)

All files: model `gpt-image-2` via EveryAPI `/v1/images/edits`, n=1. Reference image: the approved concept screenshot `ref.png` (n4_academy). Title and icon additionally use the hero character sheet (`hero_preview.png`, the hero design from the characters pass) as a second reference and were requested with quality=high, size 1536x1024 / 1024x1024. Every prompt starts with the shared style prefix:

> Game asset in exactly the art style of the reference image: bright western-fantasy anime game art, clean anime cel shading, confident clean line art, flat cel shadows with one soft gradient, crisp rim light, vivid blue-gold magic academy palette. Original design, not from any existing game or franchise. No text, no letters, no numbers, no runes that look like letters, no watermark, no UI, no frame, no border, no cast shadow on the ground.

Sprite post-processing (ImageMagick 7): `-channel A -level 3%,100%` to clear faint alpha noise, `-trim +repage`, fit within (max-4) px, 2 px transparent border, PNG32. Max sizes: weapons 192, pickups 160, decor and landmarks 384, fx spark 96 / mote 64 / ring 128.

Effects additionally: RGB set to pure white, alpha = original alpha x luminance, `-level 0,92%`, so they can be tinted in code.

Ground post-processing: centre square crop, resize 512x512, colour adjust (courtyard `-modulate 104,60,100`; forest `-modulate 106,62,100 +level 8%,100%`; ruins `-modulate 102,80,100`), made seamless by rolling by half (`-roll +256+256`) and laying the un-rolled original over the rolled image's seams through a feathered cross mask (80 px bands, blur 0x22); verified by 3x3 tiling; JPEG q88.

Title: resize 1920x1080, JPEG q85; its loading stand-in `resources/ui/title_small.jpg` is `title.jpg` resized to 64x36, blurred (`-blur 0x1.2`), metadata stripped, JPEG q80. Icon: resize 1024x1024, alpha off, PNG24.

### Files and exact prompts (text after the shared prefix)

#### `resources/sprites/weapons/star.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/star.png.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a cyan magic blade: a slender floating crystal sword blade glowing bright cyan, faceted ice-blue crystal edge, small gold and white cross-guard with a tiny blue gem, no hand. Drawn pointing diagonally up-right, seen from above. Glowing soft cyan aura close to the blade. 

#### `resources/sprites/weapons/bubble.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/bubble.png.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: an arcane orb: a glowing translucent sphere of bright cyan-blue magic energy with a golden armillary ring around it (two thin gold orbit rings crossing), soft inner glow and sparkle. Round, symmetrical, readable at small size. 

#### `resources/sprites/weapons/yoyo.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/yoyo.png.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a golden chakram: a round throwing ring of polished gold with blade-edged rim and four short points, white enamel inlay and one small cyan gem at the center hub, seen flat from directly above. Symmetrical, circular, readable at small size. 

#### `resources/sprites/weapons/lolly.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/lolly.png.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a floating grimoire: an open magic spellbook with a deep navy blue leather cover and gold corner fittings and a gold compass-star emblem, pages fanned open glowing softly with warm gold light, a few small gold sparkles above the pages. Seen from slightly above, three-quarter view. The pages show only abstract glowing swirls, no writing. 

#### `resources/sprites/weapons/zap.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/zap.png.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a storm crystal: a sharp elongated double-pointed crystal of bright electric cyan and white, with small crackling lightning arcs wrapping around it, a thin gold band around its middle. Vertical, compact, readable at small size. 

#### `resources/sprites/weapons/comet.png`

The evolved form of `star` (Comet Blade). Background: transparent. Quality: high, size 1024x1024. References: the in-repository weapon it evolves from, `resources/sprites/weapons/star.png` (the evolved forms were added after the first pass, so each takes its base weapon as its style and shape reference instead of ref.png). Post-processing as above. The first take kept the base blade's cyan and read as the same blade at icon size, so the prompt asks for gold and white; this is the second take.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a comet blade, the evolved form of the crystal blade in the reference: a broad floating crystal sword blade of radiant white and pale gold crystal, its tip crowned by a large bright gold four-pointed star, a wide sweeping comet tail of cyan and white light trailing back from the star along both sides of the blade, an ornate gold winged cross-guard with a large cyan gem, no hand. Drawn pointing diagonally up-right, seen from above. Same outline weight and rendering as the reference weapon, clearly a grander, different object than it: gold and white where the reference is cyan. Readable at small size.

#### `resources/sprites/weapons/tide.png`

The evolved form of `bubble` (Tidal Orb). Background: transparent. Quality: high, size 1024x1024. References: the in-repository weapon it evolves from, `resources/sprites/weapons/bubble.png` (the evolved forms were added after the first pass, so each takes its base weapon as its style and shape reference instead of ref.png). Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a tidal orb, the evolved form of the arcane orb in the reference: a glowing sphere of swirling deep teal and aqua sea water with a white-foam wave curling around inside it, held by three thin gold armillary rings set with small white pearls, a few water droplets circling it. Round, symmetrical. Same outline weight and rendering as the reference weapon, clearly a grander, different object than it. Readable at small size.

#### `resources/sprites/weapons/vortex.png`

The evolved form of `yoyo` (Gravity Wheel). Background: transparent. Quality: high, size 1024x1024. References: the in-repository weapon it evolves from, `resources/sprites/weapons/yoyo.png` (the evolved forms were added after the first pass, so each takes its base weapon as its style and shape reference instead of ref.png). Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a gravity wheel, the evolved form of the golden chakram in the reference: a heavier round gold wheel with six curved hooked blades swept in a spiral like a pinwheel, its centre a deep violet and navy swirling vortex with a bright white core, faint violet spiral glow between the blades, seen flat from directly above. Circular, symmetrical. Same outline weight and rendering as the reference weapon, clearly a grander, different object than it. Readable at small size.

#### `resources/sprites/weapons/meteor.png`

The evolved form of `lolly` (Meteor Tome). Background: transparent. Quality: high, size 1024x1024. References: the in-repository weapon it evolves from, `resources/sprites/weapons/lolly.png` (the evolved forms were added after the first pass, so each takes its base weapon as its style and shape reference instead of ref.png). Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a meteor tome, the evolved form of the floating grimoire in the reference: an open magic spellbook with a deep navy cover, heavier ornate gold corner fittings and clasps and a gold star emblem, a blazing orange-gold meteor with a short fiery tail bursting up out of its open pages, small embers and gold sparkles around it. Seen from slightly above, three-quarter view. The pages show only abstract glowing swirls, no writing. Same outline weight and rendering as the reference weapon, clearly a grander, different object than it. Readable at small size.

#### `resources/sprites/weapons/tempest.png`

The evolved form of `zap` (Tempest Crystal). Background: transparent. Quality: high, size 1024x1024. References: the in-repository weapon it evolves from, `resources/sprites/weapons/zap.png` (the evolved forms were added after the first pass, so each takes its base weapon as its style and shape reference instead of ref.png). Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a tempest crystal, the evolved form of the storm crystal in the reference: a tall central double-pointed crystal of electric violet-blue and white flanked by two smaller crystal shards, a ring of dark navy storm cloud wrapped around its middle with a gold band, thick bright white-cyan lightning bolts crackling around it. Vertical, compact. Same outline weight and rendering as the reference weapon, clearly a grander, different object than it. Readable at small size.

#### `resources/sprites/pickups/candy.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/candy.png.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a rune shard pickup: a small glowing faceted crystal gem, bright cyan-blue, diamond-shaped, with a small golden setting at its base and a bright highlight, like the blue crystal pickups in the reference. Compact, readable at small size. 

#### `resources/sprites/pickups/box.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/box.png.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a treasure chest pickup: a closed small wooden treasure chest heavily trimmed in shiny gold with navy blue panels and a glowing cyan gem lock, seen from slightly above in three-quarter view, like the golden chest in the reference. Compact, readable at small size. 

#### `resources/sprites/pickups/heart.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/heart.png.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a healing potion pickup: a round glass potion flask with a gold cap and gold filigree neck, filled with glowing bright cyan-turquoise liquid with a tiny white heart-shaped sparkle reflection inside, cork with gold wire. Compact, readable at small size. 

#### `resources/sprites/pickups/magnet.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/magnet.png.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a lodestone charm pickup: a horseshoe-shaped magnet charm made of polished gold with two bright cyan crystal tips at its ends, a small gold loop at the top, faint golden magnetic sparkle arcs between the tips. Compact, readable at small size. 

#### `resources/sprites/pickups/might.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository pickups `resources/sprites/pickups/candy.png` and `resources/sprites/pickups/magnet.png` (the boost pickups were added after the first pass, so they take the finished pickups as their style reference instead of ref.png). Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a might crystal pickup: a sharp faceted crystal shard glowing bright crimson-red with a hot orange core, small golden setting at its base, a few small flame-like sparks around it. Same size, outline weight and rendering as the reference pickups. Compact, readable at small size.

#### `resources/sprites/pickups/haste.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository pickups `resources/sprites/pickups/candy.png` and `resources/sprites/pickups/magnet.png` (the boost pickups were added after the first pass, so they take the finished pickups as their style reference instead of ref.png). Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a haste charm pickup: a round gold-rimmed medallion holding a bright emerald-green whirlwind spiral, two curved green wind streaks sweeping around its rim. Same size, outline weight and rendering as the reference pickups. Compact, readable at small size.

#### `resources/sprites/pickups/reach.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository pickups `resources/sprites/pickups/candy.png` and `resources/sprites/pickups/magnet.png` (the boost pickups were added after the first pass, so they take the finished pickups as their style reference instead of ref.png). Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a reach ring pickup: a thin glowing violet-purple halo ring seen at a slight angle, a small golden star travelling on the ring, faint violet sparkle inside. Same size, outline weight and rendering as the reference pickups. Compact, readable at small size.

#### `resources/sprites/pickups/multi.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository pickups `resources/sprites/pickups/candy.png` and `resources/sprites/pickups/magnet.png` (the boost pickups were added after the first pass, so they take the finished pickups as their style reference instead of ref.png). Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a multiply charm pickup: three small glowing white-gold stars clustered in a little triangle on a tiny gold clasp, soft golden sparkle. Same size, outline weight and rendering as the reference pickups. Compact, readable at small size.

#### `resources/sprites/pickups/vigor.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository pickups `resources/sprites/pickups/candy.png` and `resources/sprites/pickups/magnet.png`, like the boost pickups. Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a vigor amulet pickup: a plump heart-shaped crystal glowing warm rose-pink with a soft white inner light, held in a small gold locket frame with a tiny gold loop at the top, a few small pink sparkles around it. Same size, outline weight and rendering as the reference pickups. Compact, readable at small size.

#### `resources/sprites/pickups/swift.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository pickups `resources/sprites/pickups/candy.png` and `resources/sprites/pickups/magnet.png`, like the boost pickups. Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a swift charm pickup: a single small winged sandal in white and pale sky-blue leather with gold trim, two little feathered white wings at its heel, a couple of short pale-blue speed streaks behind it. Same size, outline weight and rendering as the reference pickups. Compact, readable at small size.

#### `resources/sprites/pickups/guard.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository pickups `resources/sprites/pickups/candy.png` and `resources/sprites/pickups/magnet.png`, like the boost pickups. Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a guard crest pickup: a small round heraldic shield of polished bronze with a bright amber-orange enamel face and a raised gold rim, a simple gold star boss at its centre, a warm amber glint along its edge. Same size, outline weight and rendering as the reference pickups. Compact, readable at small size.

#### `resources/sprites/pickups/regen.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository pickups `resources/sprites/pickups/candy.png` and `resources/sprites/pickups/magnet.png`, like the boost pickups. Post-processing as above.

> A single isolated object, centered, fully visible with margin, on a fully transparent background. Nothing else in the image. Subject: a regeneration sprig pickup: a short sprig of three fresh lime-green leaves curling around a tiny gold stem, a glowing round dew drop of bright yellow-green light at its tip, a few small green-gold sparkles. Same size, outline weight and rendering as the reference pickups. Compact, readable at small size.

#### `resources/sprites/decor/flowers_courtyard.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/flowers_courtyard.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a lush round blue hydrangea bush with clusters of blue and periwinkle flowers and fresh green leaves, like the hydrangeas in the reference. 

#### `resources/sprites/decor/flowers_forest.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/flowers_forest.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a small patch of wildflowers: soft white daisies, pale yellow and light blue small blossoms among fresh green grass tufts and ferns, low and wide. 

#### `resources/sprites/decor/flowers_ruins.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/flowers_ruins.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a cluster of crystal flowers: delicate flowers whose petals are translucent pale cyan crystal, glowing softly, on silvery-green stems with a few small leaves, low and wide. 

#### `resources/sprites/decor/rock_courtyard.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/rock_courtyard.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a rune-carved standing stone: a chunky pale grey granite block with a glowing cyan eight-pointed star inside a circle carved into its face, small blue hydrangeas at its base. The carving is a simple geometric star emblem, nothing resembling a letter or number. 

#### `resources/sprites/decor/rock_forest.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/rock_forest.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a mossy boulder: a rounded grey boulder covered with soft bright green moss on top, a few small ferns at its base. 

#### `resources/sprites/decor/rock_ruins.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/rock_ruins.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a broken ancient pillar: a short fallen-and-broken pale marble column stump with fluted sides, cracked top, a few small cyan crystals growing at its base. 

#### `resources/sprites/decor/mushroom_courtyard.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/mushroom_courtyard.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: an ornate iron lantern post: a slim dark iron street lamp post with gold accents and a warm glowing lantern on top, on a small stone base. Tall and narrow. 

#### `resources/sprites/decor/mushroom_forest.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/mushroom_forest.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a cluster of glowing magic mushrooms: three to five mushrooms with pale blue-white caps that glow softly cyan from underneath, small gold spots, among a few grass blades. 

#### `resources/sprites/decor/mushroom_ruins.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/mushroom_ruins.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a floating crystal lamp: a pale cyan glowing crystal floating above a small carved stone pedestal with gold trim, light sparkles around it. Tall and narrow. 

#### `resources/sprites/decor/puddle_courtyard.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/puddle_courtyard.png.

> A single isolated flat ground marking, seen from directly above (perfectly top-down, flat on the ground, no perspective), centered, fully visible, on a fully transparent background, nothing else. Very soft and low contrast, semi-transparent looking, subtle. Subject: a faint glowing magic circle drawn on the ground: thin concentric pale gold and soft cyan lines, a simple star polygon and small abstract dot ornaments inside, glowing softly, very subtle. Abstract geometric patterns only, no letters or writing. 

#### `resources/sprites/decor/puddle_forest.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/puddle_forest.png.

> A single isolated flat ground marking, seen from directly above (perfectly top-down, flat on the ground, no perspective), centered, fully visible, on a fully transparent background, nothing else. Very soft and low contrast, semi-transparent looking, subtle. Subject: a small round pond of clear light blue water with soft reflections, a few lily pads and a thin grassy rim, oval shape. 

#### `resources/sprites/decor/puddle_ruins.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/puddle_ruins.png.

> A single isolated flat ground marking, seen from directly above (perfectly top-down, flat on the ground, no perspective), centered, fully visible, on a fully transparent background, nothing else. Very soft and low contrast, semi-transparent looking, subtle. Subject: a cracked ancient floor plate: a round flat pale stone tile set into the ground, cracked into a few pieces, with faint thin cyan glowing lines in a simple geometric circle pattern, low contrast. No letters or writing. 

#### `resources/sprites/decor/tree_courtyard.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/tree_courtyard.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a neat round-canopy tree: a single ornamental tree with a full round bright green canopy and a short trunk, seen from above three-quarter view so mostly the canopy is visible, like a courtyard garden tree. 

#### `resources/sprites/decor/tree_forest.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/tree_forest.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a tall enchanted tree: a single tall tree with a lush layered deep-green canopy, a few tiny glowing cyan fireflies and small hanging glowing blossoms, twisted trunk visible below the canopy, seen from above three-quarter view. 

#### `resources/sprites/decor/tree_ruins.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/tree_ruins.png.

> A single isolated map decoration for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Subject: a large crystal cluster: a big cluster of tall pale blue and cyan crystal spires growing from a small rock base, glowing softly, like the floating crystals in the reference. 

#### `resources/sprites/landmarks/altar.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository decorations `resources/sprites/decor/puddle_courtyard.png` and `resources/sprites/decor/rock_courtyard.png`. Post-processing as above, fitted within 380 px (decor size).

> A single isolated map landmark for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Same outline weight and rendering as the reference decorations. Subject: a star altar: a round two-step pedestal of pale cream stone with gold trim, on top a large floating eight-pointed star crystal glowing soft gold and white, small cyan crystal shards around the pedestal's rim, a few gold sparkles. The star is a simple geometric shape. Compact and symmetrical, readable at small size, taller than wide.

#### `resources/sprites/landmarks/vault.png`

Background: transparent. Quality: high, size 1024x1024. References: the in-repository pickup `resources/sprites/pickups/box.png` and decoration `resources/sprites/decor/rock_ruins.png`. Post-processing as above, fitted within 380 px (decor size).

> A single isolated map landmark for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Same outline weight and rendering as the reference decorations. Subject: a sealed treasure vault: a squat ancient stone shrine with a heavy rounded double door of dark blue-grey stone with gold bands, the door crossed by two glowing violet chains held by a round gold seal medallion with a simple geometric star emblem, small cyan crystals at its base. Compact, readable at small size, about as wide as tall.

#### `resources/sprites/landmarks/vault_open.png`

Background: transparent. Quality: high, size 1024x1024. References: the generated still of `vault.png` resized to 1024 px (first) and the in-repository pickup `resources/sprites/pickups/box.png`, so the opened vault is the same building. Post-processing as above, fitted within 380 px (decor size).

> A single isolated map landmark for a top-down game, seen from above in a three-quarter view (camera high, looking down at about 50 degrees), centered, fully visible with margin, on a fully transparent background, nothing else in the image, no ground patch under it, no shadow. Same outline weight and rendering as the reference decorations. Subject: exactly the same treasure vault shrine as the first reference image, same shape, colours, gold bands and crystals, seen from the same angle, but opened: its double door stands wide open, the violet chains lie broken on the ground in front and the seal medallion is gone, the dark interior glows with warm soft gold light. Compact, readable at small size, about as wide as tall.

#### `resources/sprites/fx/spark.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/spark.png.

> A single small soft glowing particle effect sprite for a game, pure white and near-white only (no color, so it can be tinted in code), centered, on a fully transparent background, nothing else, soft feathered glow edges. Subject: a four-pointed star sparkle: a bright white core with four long thin pointed rays and four shorter diagonal rays, soft white bloom around it. 

#### `resources/sprites/fx/mote.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/mote.png.

> A single small soft glowing particle effect sprite for a game, pure white and near-white only (no color, so it can be tinted in code), centered, on a fully transparent background, nothing else, soft feathered glow edges. Subject: a soft round glowing mote of light: a bright white center fading smoothly to transparent at the edges, a perfectly round soft orb with gentle bloom. 

#### `resources/sprites/fx/ring.png`

Background: transparent. References: ref.png. Kept still: work/static/keep/ring.png.

> A single small soft glowing particle effect sprite for a game, pure white and near-white only (no color, so it can be tinted in code), centered, on a fully transparent background, nothing else, soft feathered glow edges. Subject: a rune circle: a thin white magic circle seen from directly above, two concentric rings with a ring of small abstract geometric glyph marks between them and a simple six-pointed star inside, white lines with soft glow, centre empty. Abstract geometric marks only, no letters. 

#### `resources/ground/courtyard.jpg`

Background: opaque. References: ref.png. Kept still: work/static/keep/ground_courtyard.png.

> A seamless tileable top-down ground texture for a game, seen from directly overhead, flat even lighting with no directional light, no vignette, no objects, no characters, no perspective, edges wrap seamlessly. Light, bright and low contrast so characters stand out on it, gentle painted anime game background style. Subject: cream and warm light-beige stone pavement, irregular large flagstones with thin soft grey-beige grout lines, very subtle wear, like the courtyard paving in the reference but lighter and calmer. 

#### `resources/ground/forest.jpg`

Background: opaque. References: ref.png. Kept still: work/static/keep/ground_forest.png.

> A seamless tileable top-down ground texture for a game, seen from directly overhead, flat even lighting with no directional light, no vignette, no objects, no characters, no perspective, edges wrap seamlessly. Light, bright and low contrast so characters stand out on it, gentle painted anime game background style. Subject: soft fresh light-green short grass, gently varied, with tiny scattered white and pale yellow flowers and a few tiny clover leaves, very even and calm. 

#### `resources/ground/ruins.jpg`

Background: opaque. References: ref.png. Kept still: work/static/keep/ground_ruins.png.

> A seamless tileable top-down ground texture for a game, seen from directly overhead, flat even lighting with no directional light, no vignette, no objects, no characters, no perspective, edges wrap seamlessly. Light, bright and low contrast so characters stand out on it, gentle painted anime game background style. Subject: pale blue-grey ancient stone floor, worn large slabs with thin cracks and faint thin pale cyan crystal veins running through the stone, cool and light. 

#### `resources/ui/title.jpg`

Background: opaque. References: ref.png + hero_preview.png. Kept still: work/static/keep/title.png.

> Wide 16:9 key art illustration for a game title screen, in the exact art style of the first reference image. The heroine is the girl from the second reference image (silver-white long flowing hair with a braid and a blue ribbon, violet eyes, navy-and-white academy coat with gold trim and gold star emblems, white frilled skirt, dark thigh-high stockings, navy and gold boots), same design. She stands on the right third of the image, three-quarter view, one hand raised casting a spell, a glowing gold and cyan magic circle under her feet, and six glowing cyan crystal magic blades orbiting around her in a ring with light trails. Setting: a sunny magic academy castle courtyard with pale stone arches, blue banners without symbols, blue hydrangeas, floating crystals and a distant castle under a bright blue sky with soft clouds. The left 40 percent of the image is calm open sky and soft courtyard background with no important detail, left empty for a logo. Bright, sunny, uplifting. No text, no logo, no letters, no UI. 

#### `assets/Icon.png`

Background: opaque. References: ref.png + hero_preview.png. Kept still: work/static/keep/icon.png.

> A square app icon illustration in the exact art style of the first reference image. Close-up portrait of the heroine from the second reference image (silver-white hair with a blue ribbon, violet eyes, navy-and-white coat collar with gold trim and a cyan gem brooch), her face large and centered, confident gentle smile, looking at the viewer. Around her head a ring of six small glowing cyan crystal magic blades orbits in a circle with light trails. Background: a bright simple blue-to-gold magic glow. Bold, simple, high contrast shapes so it reads at very small size. Fill the whole square, no border, no rounded corners, no text, no letters. 


## Characters (resources/sprites/chars/)

Files: hero, bot_frog, bot_bear, bot_cat, bot_bunny, each as <name>.png + <name>.json (atlas, frame tags walk and idle, 16 frames each, frame height 180) and <name>_portrait.png (256x256). Sources kept under work/chars/keep/ (still_<name>.png, <name>_walk.mp4, <name>_idle.mp4).

### Pipeline

- Still: gpt-image-2 via EveryAPI /v1/images/edits, background=transparent, size=1024x1536, two reference images: ref.png (approved concept n4_academy screenshot) and hero.png (the approved heroine). Prompt per character below.
- Green still: magick -size 1024x1024 xc:'#00ff00' ( still.png -trim +repage -resize x860 ) -gravity center -composite.
- Video: doubao-seedance-2.0 image-to-video via EveryAPI, 5 s, 1024x1024 request (640x640 24 fps output), no audio, no watermark. Walk and idle prompts below.
- Loop and key: tools/anim_clip.sh <video> <dir> 16 (seamless loop search, green keyed by greenness with despill); per-frame duration = real speed of the found loop.
- Atlas: tools/pack_atlas.py <name>.png <name>.json 180 125 walk=<walk clip> idle=<idle clip> (shared union crop, pivot bottom centre), then magick <name>.png -dither FloydSteinberg -colors 256 PNG8:<name>.png (palette with alpha, about 5x smaller).
- Portrait: from the transparent still, trimmed; square of 30% of the figure height from the top, centred on the face (head band 4-10% of height, plus a per-character horizontal offset: hero +0.13, bot_bear +0.14, bot_cat +0.05, bot_bunny -0.13, bot_frog 0 of the square size), Lanczos resize to 256x256.

Loops found (period frames at 24 fps / ms per atlas frame / loop error): hero walk 48/125/0.008, idle 56/146/0.008; bot_frog walk 31/81/0.021, idle 48/125/0.007; bot_bear walk 50/130/0.014, idle 59/154/0.008; bot_cat walk 55/143/0.013, idle 39/102/0.006; bot_bunny walk 31/81/0.014, idle 39/102/0.006.

### Still prompts (gpt-image-2)

#### hero

```
Draw the heroine from the second reference image again, keeping her design exactly: long flowing silver-white hair with a small braid, a navy blue ribbon and a gold star hair ornament, violet eyes, navy-and-white academy mage coat with gold trim, white ruffled cravat with a blue crystal brooch, white frilled skirt layers, long coat tails navy outside and white inside with gold embroidery, dark thigh-high stockings, navy boots with gold tips. Calm, confident gentle expression, mouth closed. Hands empty (no staff, no weapon).

Art style: exactly match the rendering of the first reference image (a bright western-fantasy anime magic academy game): clean anime cel shading, confident clean line art, flat cel shadows with one soft gradient, a crisp rim light, vivid saturated colours. Match the rendering quality of the second reference image (the heroine) so this character belongs in the same game cast. Normal anime proportions, about 6 heads tall, a teenage academy student, never chibi, never childish.
Pose and view: full body, single character, centred, NEUTRAL stance: standing relaxed and upright, arms down at the sides, feet slightly apart, ready to walk. Top-down three-quarter view seen from slightly above, facing the camera. Whole body visible from hair to shoes with a small margin, nothing cropped.
Background: fully transparent, no ground, no floor, no cast shadow, no glow, no particles, no magic effects, no frame. No text, no letters, no logo, no watermark. Original design, not from any existing game, anime or franchise.
```

#### bot_frog

```
An original young swordsman student of the same magic academy: messy short chestnut-brown hair, amber eyes, a long flowing bright red scarf around his neck, a short white-and-sky-blue academy jacket with gold buttons and trim over a light shirt, brown leather belt, a sheathed longsword at his left hip, dark trousers, brown boots. Confident friendly smirk. Hands empty, sword stays sheathed.

Art style: exactly match the rendering of the first reference image (a bright western-fantasy anime magic academy game): clean anime cel shading, confident clean line art, flat cel shadows with one soft gradient, a crisp rim light, vivid saturated colours. Match the rendering quality of the second reference image (the heroine) so this character belongs in the same game cast. Normal anime proportions, about 6 heads tall, a teenage academy student, never chibi, never childish.
Pose and view: full body, single character, centred, NEUTRAL stance: standing relaxed and upright, arms down at the sides, feet slightly apart, ready to walk. Top-down three-quarter view seen from slightly above, facing the camera. Whole body visible from hair to shoes with a small margin, nothing cropped.
Background: fully transparent, no ground, no floor, no cast shadow, no glow, no particles, no magic effects, no frame. No text, no letters, no logo, no watermark. Original design, not from any existing game, anime or franchise.
```

#### bot_bear

```
An original young knight girl student of the same magic academy: blonde hair in a high ponytail, blue eyes, light polished silver armour (breastplate, pauldrons, gauntlets, greaves) with gold trim over a white and royal-blue tabard and short pleated skirt, a short white cape, a small round shield on her back. Determined bright expression. Hands empty, no weapon in hand.

Art style: exactly match the rendering of the first reference image (a bright western-fantasy anime magic academy game): clean anime cel shading, confident clean line art, flat cel shadows with one soft gradient, a crisp rim light, vivid saturated colours. Match the rendering quality of the second reference image (the heroine) so this character belongs in the same game cast. Normal anime proportions, about 6 heads tall, a teenage academy student, never chibi, never childish.
Pose and view: full body, single character, centred, NEUTRAL stance: standing relaxed and upright, arms down at the sides, feet slightly apart, ready to walk. Top-down three-quarter view seen from slightly above, facing the camera. Whole body visible from hair to shoes with a small margin, nothing cropped.
Background: fully transparent, no ground, no floor, no cast shadow, no glow, no particles, no magic effects, no frame. No text, no letters, no logo, no watermark. Original design, not from any existing game, anime or franchise.
```

#### bot_cat

```
An original young warlock boy student of the same magic academy: dark black hair with neat bangs, teal-green eyes, a deep violet hooded cloak (hood down) over a charcoal and white academy uniform with silver trim, a small spellbook hanging at his belt, dark trousers, black boots. Calm cool expression. Hands empty, no staff, no glowing magic.

Art style: exactly match the rendering of the first reference image (a bright western-fantasy anime magic academy game): clean anime cel shading, confident clean line art, flat cel shadows with one soft gradient, a crisp rim light, vivid saturated colours. Match the rendering quality of the second reference image (the heroine) so this character belongs in the same game cast. Normal anime proportions, about 6 heads tall, a teenage academy student, never chibi, never childish.
Pose and view: full body, single character, centred, NEUTRAL stance: standing relaxed and upright, arms down at the sides, feet slightly apart, ready to walk. Top-down three-quarter view seen from slightly above, facing the camera. Whole body visible from hair to shoes with a small margin, nothing cropped.
Background: fully transparent, no ground, no floor, no cast shadow, no glow, no particles, no magic effects, no frame. No text, no letters, no logo, no watermark. Original design, not from any existing game, anime or franchise.
```

Recolor (art-direction fix, applied after the pipeline above to both bot_cat.png and bot_cat_portrait.png with the same function and parameters): the generated cloak, spellbook, tie and gems were deep violet, inside the monster-only crimson-to-violet hue family, so they were remapped to deep teal with work/redo/keep/recolor.py (Pillow + NumPy). Mask weight per colour: HSV hue 250-300 deg with a 10 deg linear feather on each side and saturation ramp 0.20-0.30; plus a second band for the quantised indigo cloak lining, hue 235-250 deg with saturation ramp 0.35-0.45 (charcoal uniform greys stay below 0.35). Masked colours keep their OKLab lightness; OKLCH hue is set to that of HSV-190 deg teal (rgb 0,170,200) plus 30% of the original hue offset from #4b2a8a, chroma x0.85, gamut-clipped by lowering chroma; the result is blended with the original by the mask weight. On the PNG8 atlas the remap is applied to palette entries only (71 of 144 entries; indices, tRNS and frame layout unchanged); on the RGBA portrait it is applied per pixel. Hair, skin, white shirt and silver trim fall outside the mask; the faint violet sheen in the black hair became a teal sheen. Pre-recolor files are kept as work/redo/keep/pre_recolor_bot_cat*.png. The still prompt above still says "deep violet"; the shipped files do not match that wording.

#### bot_bunny

```
An original young archer girl student of the same magic academy: light brown hair in a short bob with a side braid, green eyes, a forest-green hooded short cloak (hood down) over a cream tunic and brown leather corset vest, a wooden longbow and a quiver of arrows on her back, shorts with tan leggings, brown boots. Cheerful expression. Hands empty, bow stays on her back.

Art style: exactly match the rendering of the first reference image (a bright western-fantasy anime magic academy game): clean anime cel shading, confident clean line art, flat cel shadows with one soft gradient, a crisp rim light, vivid saturated colours. Match the rendering quality of the second reference image (the heroine) so this character belongs in the same game cast. Normal anime proportions, about 6 heads tall, a teenage academy student, never chibi, never childish.
Pose and view: full body, single character, centred, NEUTRAL stance: standing relaxed and upright, arms down at the sides, feet slightly apart, ready to walk. Top-down three-quarter view seen from slightly above, facing the camera. Whole body visible from hair to shoes with a small margin, nothing cropped.
Background: fully transparent, no ground, no floor, no cast shadow, no glow, no particles, no magic effects, no frame. No text, no letters, no logo, no watermark. Original design, not from any existing game, anime or franchise.
```

### Video prompts (doubao-seedance-2.0)

#### walk

```
The character walks in place with a natural walking cycle, facing the viewer, legs stepping and arms swinging naturally, clothes and hair sway with each step. The character stays exactly centred in the frame at the same size the whole time, feet at the same height; she or he does not turn around, does not rotate, does not move across the frame. Locked static camera, no zoom, no pan, no camera movement. The background stays a perfectly flat uniform pure green #00FF00 in every frame, no floor, no ground, no shadow, no light effects, no particles, no text. Same character design, same outfit and colours as the image, clean anime cel-shaded style.
```

#### idle

```
The character stands still in a relaxed idle pose with arms down, breathing gently, hair and clothes sway slightly in a soft breeze, occasionally blinks. Feet stay planted. The character stays exactly centred in the frame at the same size the whole time, feet at the same height; she or he does not turn around, does not rotate, does not move across the frame. Locked static camera, no zoom, no pan, no camera movement. The background stays a perfectly flat uniform pure green #00FF00 in every frame, no floor, no ground, no shadow, no light effects, no particles, no text. Same character design, same outfit and colours as the image, clean anime cel-shaded style.
```

## Monsters (resources/sprites/monsters/)

All five monsters were made the same way. Still: gpt-image-2 via /v1/images/edits with the approved concept screenshot ref.png as the single style reference, background=transparent. Post-processing of the still: magick -trim +repage, then composited centred on a 1024x1024 flat #00ff00 canvas, fitted into a box of N x N px (blob 820, jelly 740, shroom 840, puff 780, bigblob 820). Animation: doubao-seedance-2.0 image-to-video (5 s, 640x640, 24 fps) from the green still. Loop extraction and keying: anim_clip.sh (seamless loop search, 16 frames sampled over one period, green removed by greenness with despill). Atlas: pack_atlas.py <id>.png <id>.json <frameHeight> 100 move=<clip> (shared crop, Lanczos resize to frame height, pivot bottom centre, per-frame duration from the loop's real speed). Frame height 160 (bigblob 240).

Recolour (issue #30, applied after the pipeline above to blob.png, jelly.png, shroom.png, puff.png and bigblob.png; the JSONs are unchanged): the generated atlases were all the same magenta-purple, so each kind was given its own colour offline with ImageMagick 7.1.2. The whole atlas goes through one transform with fixed parameters, so every frame of an animation gets the same colours. The body is a gradient map of the Rec709 luma through a per-kind ramp whose dark end is the shared near-black violet #140a1c (the enemy cue: dark corrupted shading and outline); the glowing parts (eyes, mouths, runes, cloak edges, crystal cores) are picked by a soft mask on HSL saturation (-level 45%,75%) times HSL lightness (-level 40%,62%) and mapped through a separate glow ramp; alpha is copied from the source unchanged. A ramp is 1x256 px, made of equal vertical segments of `-size 1xN gradient:A-B` appended top to bottom (first colour at luma 0).

    recolour SRC OUT BODY GLOW LEVEL:
    magick SRC -write mpr:src +delete \
      \( mpr:src -alpha off -colorspace HSL -separate -delete 0 \
         \( -clone 0 -level 45%,75% \) \( -clone 1 -level 40%,62% \) -delete 0,1 \
         -compose multiply -composite -write mpr:mask +delete \) \
      \( mpr:src -alpha off -grayscale Rec709Luma -level LEVEL BODY -clut \) \
      \( mpr:src -alpha off -grayscale Rec709Luma GLOW -clut \) \
      mpr:mask -compose over -composite \
      \( mpr:src -alpha extract \) -alpha off -compose copy_opacity -composite \
      -strip -define png:color-type=6 OUT

| Atlas | Body ramp (luma 0 to 1) | Luma -level | Glow ramp |
|---|---|---|---|
| blob.png (teal-green) | #140a1c #0c3430 #16705a #38b088 #b8eed8 | 0,45% | lime: #1a3a08 #7ad21e #d8ff5a #fbffd8 |
| jelly.png (fiery orange-red) | #140a1c #4a1010 #a8281a #ef6a28 #ffd0a0 | 0,55% | yellow-orange: #4a2a00 #ff9a1a #ffe05a #fffbe0 |
| shroom.png (grey-brown stone) | #140a1c #2e2420 #5a4a40 #8e7d6e #cfc2b2 | 0,45% | molten: #3a0e00 #e0500a #ffa030 #fff0c0 |
| puff.png (ash grey) | #140a1c #2c2a2e #5a575c #9c999e #e9e8ea | 0,40% | magenta: #3a0a30 #c02a9a #ff5ad2 #ffd0f4 |
| bigblob.png (deep violet) | #140a1c #2c0f4a #5a1f8f #9a52d6 #e2c4ff | 0,45% | magenta: #3a0a30 #c02a9a #ff5ad2 #ffd0f4 |

The prompts below still describe the generated crimson-to-violet colours; the shipped files do not match that wording. The phantom lord `phantom` reuses puff.png and the final boss `colossus` reuses shroom.png; both are recoloured violet in code (`monsterTints` in `internal/view/art.go`).

### blob.png / blob.json

- Still prompt (gpt-image-2, ref: ref.png):

    Game sprite, one single creature, isolated on a fully transparent background, no ground, no cast shadow, no scenery, no text, no letters, no frame. Art style matches the reference image exactly: bright western-fantasy anime game art, clean anime cel shading, confident clean dark line art, flat cel shadows with one soft gradient, crisp bright rim light, saturated vivid colours. Top-down three-quarter view (seen from slightly above), facing the camera, whole body visible and centred. Palette: the creature is strictly in the deep crimson to violet enemy colour family (deep crimson, wine red, magenta, purple, violet, near-black plum), accents of glowing magenta or hot pink; no blue, no green, no gold. Menacing but appealing original anime fantasy monster, strong readable silhouette that reads at 50 pixels. Original design, not from any existing franchise.
    Subject: a shadow slime. A round, glossy, dome-shaped blob of dark violet-to-crimson living shadow ooze, semi-solid with opaque edges, a lighter magenta glossy highlight on top, two glowing narrow angry magenta eyes and a small jagged grin, a few small dark drips at the base, wisps of dark purple smoke rising from its top. Compact and slightly wider than tall.

- Video prompt (doubao-seedance-2.0, input: green still):

    Animation: the shadow slime bounces in place: it squashes down wide, then stretches up tall and springs a little, lands and squashes again, its glossy body jiggling, the smoke wisps on top swaying, eyes glowing. The camera is completely locked: a static tripod shot, no zoom, no pan, no tilt, no camera movement at all. The creature stays exactly in the centre of the frame, in place, it does not travel, turn around or leave the frame, and stays the same size. The background stays a perfectly flat, uniform, pure bright green (#00ff00) with no gradient, no shadow, no lighting change, no particles on it, no ground. Keep the exact same character design, colours, line art and anime cel-shaded style as the image. The motion is a short smooth cycle of about one second that repeats identically over and over, a seamless loop.

### jelly.png / jelly.json

- Still prompt (gpt-image-2, ref: ref.png):

    Game sprite, one single creature, isolated on a fully transparent background, no ground, no cast shadow, no scenery, no text, no letters, no frame. Art style matches the reference image exactly: bright western-fantasy anime game art, clean anime cel shading, confident clean dark line art, flat cel shadows with one soft gradient, crisp bright rim light, saturated vivid colours. Top-down three-quarter view (seen from slightly above), facing the camera, whole body visible and centred. Palette: the creature is strictly in the deep crimson to violet enemy colour family (deep crimson, wine red, magenta, purple, violet, near-black plum), accents of glowing magenta or hot pink; no blue, no green, no gold. Menacing but appealing original anime fantasy monster, strong readable silhouette that reads at 50 pixels. Original design, not from any existing franchise.
    Subject: a small winged imp. A small mischievous demon imp with crimson-red skin shading to violet, two small curved horns, big bat wings spread wide (membranes dark violet-magenta), glowing magenta eyes, a toothy sly grin, pointed ears, a thin tail ending in a spade tip, small clawed hands raised. Hovering in mid-air with wings spread, legs tucked. Opaque solid design.

- Video prompt (doubao-seedance-2.0, input: green still):

    Animation: the winged imp hovers in place, flapping its bat wings in strong regular beats (wings sweep up and down fully), its body bobbing slightly up and down with each flap, tail swaying, grinning. The camera is completely locked: a static tripod shot, no zoom, no pan, no tilt, no camera movement at all. The creature stays exactly in the centre of the frame, in place, it does not travel, turn around or leave the frame, and stays the same size. The background stays a perfectly flat, uniform, pure bright green (#00ff00) with no gradient, no shadow, no lighting change, no particles on it, no ground. Keep the exact same character design, colours, line art and anime cel-shaded style as the image. The motion is a short smooth cycle of about one second that repeats identically over and over, a seamless loop.

### shroom.png / shroom.json

- Still prompt (gpt-image-2, ref: ref.png):

    Game sprite, one single creature, isolated on a fully transparent background, no ground, no cast shadow, no scenery, no text, no letters, no frame. Art style matches the reference image exactly: bright western-fantasy anime game art, clean anime cel shading, confident clean dark line art, flat cel shadows with one soft gradient, crisp bright rim light, saturated vivid colours. Top-down three-quarter view (seen from slightly above), facing the camera, whole body visible and centred. Palette: the creature is strictly in the deep crimson to violet enemy colour family (deep crimson, wine red, magenta, purple, violet, near-black plum), accents of glowing magenta or hot pink; no blue, no green, no gold. Menacing but appealing original anime fantasy monster, strong readable silhouette that reads at 50 pixels. Original design, not from any existing franchise.
    Subject: a rune golem. A hulking stocky golem built from chunky blocks of dark plum-violet stone with crimson undertones, heavy fists and short thick legs, a small head sunk between massive shoulders, deep glowing magenta eyes, and carved rune glyph lines (abstract geometric symbols, not letters) glowing hot pink-magenta across its chest, shoulders and fists. Standing ready in a wide stance, facing the camera.

- Video prompt (doubao-seedance-2.0, input: green still):

    Animation: the rune golem stomps heavily in place, lifting one stone foot and slamming it down, then the other, its massive shoulders and fists swaying with the weight, the magenta runes on its body pulsing brighter with each stomp. The camera is completely locked: a static tripod shot, no zoom, no pan, no tilt, no camera movement at all. The creature stays exactly in the centre of the frame, in place, it does not travel, turn around or leave the frame, and stays the same size. The background stays a perfectly flat, uniform, pure bright green (#00ff00) with no gradient, no shadow, no lighting change, no particles on it, no ground. Keep the exact same character design, colours, line art and anime cel-shaded style as the image. The motion is a short smooth cycle of about one second that repeats identically over and over, a seamless loop.

### puff.png / puff.json

- Still prompt (gpt-image-2, ref: ref.png):

    Game sprite, one single creature, isolated on a fully transparent background, no ground, no cast shadow, no scenery, no text, no letters, no frame. Art style matches the reference image exactly: bright western-fantasy anime game art, clean anime cel shading, confident clean dark line art, flat cel shadows with one soft gradient, crisp bright rim light, saturated vivid colours. Top-down three-quarter view (seen from slightly above), facing the camera, whole body visible and centred. Palette: the creature is strictly in the deep crimson to violet enemy colour family (deep crimson, wine red, magenta, purple, violet, near-black plum), accents of glowing magenta or hot pink; no blue, no green, no gold. Menacing but appealing original anime fantasy monster, strong readable silhouette that reads at 50 pixels. Original design, not from any existing franchise.
    Subject: a wraith. A hooded spectral wraith with a tattered violet-crimson cloak whose lower body tapers into a few flowing ragged tails instead of legs, a dark hollow hood with two glowing magenta eyes, thin clawed spectral hands reaching forward, soft lavender-pink glow along the cloak edges. Important: the whole figure is fully OPAQUE with soft but solid edges, no transparency, no see-through parts, no smoke or mist fading out, the cloak tails end in clean pointed tips.

- Video prompt (doubao-seedance-2.0, input: green still):

    Animation: the wraith floats and bobs gently up and down in place, its ragged cloak tails rippling and trailing like flames in a slow wind, clawed hands swaying menacingly, eyes glowing. The wraith stays fully opaque and solid, no fading, no transparency, no mist or smoke particles. The camera is completely locked: a static tripod shot, no zoom, no pan, no tilt, no camera movement at all. The creature stays exactly in the centre of the frame, in place, it does not travel, turn around or leave the frame, and stays the same size. The background stays a perfectly flat, uniform, pure bright green (#00ff00) with no gradient, no shadow, no lighting change, no particles on it, no ground. Keep the exact same character design, colours, line art and anime cel-shaded style as the image. The motion is a short smooth cycle of about one second that repeats identically over and over, a seamless loop.

### bigblob.png / bigblob.json

- Still prompt (gpt-image-2, ref: ref.png):

    Game sprite, one single creature, isolated on a fully transparent background, no ground, no cast shadow, no scenery, no text, no letters, no frame. Art style matches the reference image exactly: bright western-fantasy anime game art, clean anime cel shading, confident clean dark line art, flat cel shadows with one soft gradient, crisp bright rim light, saturated vivid colours. Top-down three-quarter view (seen from slightly above), facing the camera, whole body visible and centred. Palette: the creature is strictly in the deep crimson to violet enemy colour family (deep crimson, wine red, magenta, purple, violet, near-black plum), accents of glowing magenta or hot pink; no blue, no green, no gold. Menacing but appealing original anime fantasy monster, strong readable silhouette that reads at 50 pixels. Original design, not from any existing franchise.
    Subject: a great shadow slime boss. A huge, imposing dome-shaped mass of glossy dark violet-to-deep-crimson living shadow ooze, opaque, with a crown of jagged dark amethyst-violet crystals growing from the top of its head, glowing magenta crystal cores, two large fierce glowing magenta eyes and a wide jagged fanged maw, a few thick drips at its base, magenta rim light. Shape: a tall, plump, rounded dome, about as tall as it is wide (NOT flat, NOT pancake-shaped), the crystal crown tall and prominent on top. Much more menacing and regal than a regular slime.

- Video prompt (doubao-seedance-2.0, input: green still):

    Animation: the great shadow slime boss wobbles and pulses in place: its huge glossy body swells and contracts like a heartbeat, jiggling side to side, the drips at its base wobbling, the magenta glow in its maw and eyes and the crystals of its crown pulsing brighter and dimmer. It does not move across the frame. The camera is completely locked: a static tripod shot, no zoom, no pan, no tilt, no camera movement at all. The creature stays exactly in the centre of the frame, in place, it does not travel, turn around or leave the frame, and stays the same size. The background stays a perfectly flat, uniform, pure bright green (#00ff00) with no gradient, no shadow, no lighting change, no particles on it, no ground. Keep the exact same character design, colours, line art and anime cel-shaded style as the image. The motion is a short smooth cycle of about one second that repeats identically over and over, a seamless loop.


## Audio (`resources/audio/`)

All audio generated through EveryAPI with ElevenLabs models; no reference audio. Post-processed with ffmpeg 8 (macOS, `aac_at` AudioToolbox encoder for AAC).

### theme.m4a

- Model: ElevenLabs `music_v2_5` via `POST /v1/music`, `music_length_ms: 80000`, `force_instrumental: true`, `response_format: mp3_44100_192` (no seed: the upstream refuses `seed` together with `prompt`).
- Prompt: "Light, adventurous fantasy orchestral game music loop for a bright magic academy. Upbeat and magical, 120 BPM, major key. Pizzicato and spiccato strings drive the rhythm, flute and clarinet carry a playful, heroic melody, glockenspiel and celesta sparkles, light frame drum, tambourine and snare percussion, warm french horn swells, and a soft wordless choir pad in the background (no lyrics, no words). Sunny, curious, energetic but not aggressive, like exploring a castle courtyard full of crystals. Steady tempo and consistent energy from start to end, no fade-in, no fade-out, no big ending, so it can loop seamlessly."
- Post-processing: tempo measured at exactly 120 BPM by onset autocorrelation (downbeat at ~0 s). Loop length 3175424 samples (72.005 s, 36 bars, and a whole number of 1024-sample AAC frames so the encoder adds no tail padding). The 4 s that follow the loop point (samples 3175424-3351824) are crossfaded (quarter-sine, equal power) into the first 4 s, so the end of the file runs straight into its start. Gain -1.2 dB, AAC-LC 128 kb/s stereo 44.1 kHz, `+faststart`. Result: 72.0 s, 1.17 MB, -16.1 LUFS integrated, true peak -2.5 dBFS.

### Sound effects

Model: ElevenLabs `eleven_text_to_sound_v2` via `POST /v1/sound-generation`, `response_format: mp3_44100_128`. Post-processing for every effect: downmix to mono 44.1 kHz, trim leading silence (-50 dB; swish at -32 dB with 60 ms pre-roll) and trailing silence (-48 dB), cap at 1.5 s, 3 ms fade-in and 30 ms fade-out, peak-normalize to -1 dBFS (measured on float with astats), 16-bit PCM WAV.

| File | duration_seconds / prompt_influence | Prompt | Final |
|---|---|---|---|
| hit.wav | 0.6 / 0.6 | Crisp magical sword slash impact: a quick bright blade hit with a shimmering arcane sparkle tail, fantasy game hit sound, punchy, clean, no voice, no music | 0.60 s, -17.7 LUFS |
| heavy.wav | 1.0 / 0.6 | Heavy arcane thump: a deep powerful magical impact with a low boom and a short glowing crystalline crackle, fantasy game heavy hit, punchy, tight, no voice, no music | 1.00 s, -20.7 LUFS |
| clang.wav | 1.0 / 0.6 | Two enchanted steel blades clashing: a bright metallic sword clang with a ringing magical shimmer, fantasy game parry sound, crisp, no voice, no music | 1.00 s, -16.8 LUFS |
| pickup.wav | 0.7 / 0.6 | Bright crystal chime pickup: a single sparkling glassy bell ding with a tiny upward shimmer, fantasy game item collect sound, clean, no voice | 0.68 s, -15.6 LUFS |
| levelup.wav | 1.5 / 0.6 | Short magical level up fanfare: a quick bright orchestral brass and bell flourish with a rising sparkling shimmer, fantasy game level up jingle, triumphant, no voice | 1.48 s, -14.1 LUFS |
| hurt.wav | 0.6 / 0.5 | Player hurt sound effect for an action game: a dull padded impact thump with a short swoosh, medium loudness, no voice, no music | 0.60 s, -14.9 LUFS |
| zap.wav | 0.8 / 0.6 | Electric crystal zap: a sharp crackling lightning spark burst with a glassy crystal ring, fantasy magic electricity sound, crisp, no voice, no music | 0.80 s, -14.8 LUFS |
| swish.wav | 0.6 / 0.6 | Fast sword blade whoosh through the air, a clean sharp swish swing, fantasy game weapon swing, no impact, no voice, no music | 0.50 s, -18.4 LUFS |
| chest.wav | 1.5 / 0.6 | Wooden treasure chest creaking open with a latch click, followed by a magical golden sparkle shimmer, fantasy game chest open sound, no voice, no music | 1.31 s, -18.5 LUFS |
| lose.wav | 1.5 / 0.8 | Descending sad harp glissando sliding downward from high to low pitch, ending on a soft low note, fantasy game over sound, no voice, no drums | 1.26 s, -11.1 LUFS |

Rejected takes: a first hurt take ("Soft muffled body impact with a short dull whoosh ...") came back almost silent (peak -25 dBFS, noise only); a first lose take ("Gentle descending melancholic motif: four soft harp and celesta notes ...") was one sustained chord with no descending motion, and a glockenspiel variant held a single pitch.

### Synthesized sounds (no files)

The result card's four sounds and the weapons' shatter are made in code at load time (`internal/view/synth.go`), not shipped as files: original procedural synthesis (sine partials and seeded white noise through simple filters and the game library's reverb), with no samples or recordings, so there is nothing to credit and they are as free as the code. Each is mono 44.1 kHz, peak-normalized to -1 dBFS and the same on every load. Loudness measured with ffmpeg 8's `ebur128` on the WAVs `SYNTH_DUMP` writes (see `TestSynthesizedSoundsAreSound`):

| Sound | What it is | Final |
|---|---|---|
| tick | the score's count-up: a 50 ms tap of 2650 Hz and its octave over a 2 ms noise click, played faster as the count climbs | 0.05 s, -12.9 LUFS (measured looped, as one tap is shorter than the meter's 400 ms window) |
| chime | the score landing: a glassy bell (five inharmonic partials) on E6 with B6 struck 35 ms after, in a small room | 1.10 s, -14.4 LUFS |
| sparkle | a new record or a top-3 place: bells climbing C6 E6 G6 C7 E7 60 ms apart over high-passed (6.5 kHz) noise shimmer, in a larger room | 1.50 s, -12.9 LUFS |
| whoosh | the card's entrance: white noise through a band-pass sweeping 350 Hz to 2.65 kHz, swelling and fading | 0.50 s, -11.0 LUFS |
| shatter | a weapon item shattering against a higher-level one: an 18 ms snap and a decaying hiss of noise high-passed at 1.2 kHz, a thump falling from 140 Hz to 70 Hz, and 26 glassy tinkles (pairs of inharmonic partials between 2.4 and 7.5 kHz, decaying in 25-75 ms, most in the first 0.15 s) | 0.75 s, -18.0 LUFS |
