extends "res://screens/screen.gd"


var group := "video"


func present() -> void:
	clear()
	var settings: Dictionary = cli(["settings", "show"]).get("settings", {})
	var native: Dictionary = settings.get("native", {})
	match group:
		"audio":
			_audio(native)
		"controls":
			_controls()
		"game":
			_game()
		_:
			_video(native)
	button("Back", app.show_settings)
	focus()


func _video(native: Dictionary) -> void:
	title("MELEE UNLOCKED VIDEO", 36)
	button("FPS: %s" % _fps_label(native.get("fps", 60)),
		_cycle.bind("fps", [60, 120, -1, 0]))
	label("60 or 120 caps the display. Monitor follows the screen; Unlocked removes the cap.", 0.6)
	button("Internal resolution: %s" % _scale_label(native.get("scale", 0)),
		_cycle.bind("scale", [0, 1, 2, 3, 4, 5, 6, 7, 8]))
	button("Aspect: %s" % _aspect_label(native.get("aspect", 0)),
		_cycle.bind("aspect", [0, 1, 2, 3, 4]))
	button("Widescreen: %s" % _on_off(native.get("widescreen", true)),
		_toggle.bind("widescreen"))
	button("VSync: %s" % _on_off(native.get("vsync", false)),
		_toggle.bind("vsync"))
	button("Show FPS: %s" % _on_off(native.get("show_fps", false)),
		_toggle.bind("show_fps"))
	label("These settings are written to Melee Unlocked before each launch.", 0.6)


func _audio(native: Dictionary) -> void:
	title("MELEE UNLOCKED AUDIO", 36)
	_slider("Game volume", "volume", int(native.get("volume", 70)))
	_slider("Music volume", "music", int(native.get("music", 100)))
	label("Game volume covers fighters and effects; music is the disc soundtrack.", 0.6)


func _controls() -> void:
	title("MELEE UNLOCKED CONTROLS", 36)
	label("Melee Unlocked detects GameCube adapters, box controllers and pads directly.", 0.75)
	label("Button remapping, deadzones and online sign-in are in its advanced panel.", 0.65)
	button("Open advanced settings", app.open_native_settings)
	button("Melee Unlocked launcher", app.open_native_launcher)


func _game() -> void:
	title("MELEE UNLOCKED", 36)
	var native_apps: Dictionary = app.status.get("apps", {}).get("native", {})
	var settings: Dictionary = app.status.get("settings", {})
	var native_iso: String = text_value(settings.get("native_iso"), "")
	label("Version: %s" % text_value(native_apps.get("version"), "not installed"), 0.8)
	label("Game: %s" % (native_iso.get_file() if native_iso != "" else "vanilla Melee not found"), 0.8)
	label("The native build only runs vanilla Melee 1.02. Use stable or beta for Training Mode and mods.", 0.65)
	button("Open advanced settings", app.open_native_settings)
	button("Melee Unlocked launcher", app.open_native_launcher)


func _slider(text: String, key: String, value: int) -> void:
	var value_label: Label = label("%s: %d%%" % [text, value], 0.8)
	var slider := HSlider.new()
	slider.min_value = 0
	slider.max_value = 100
	slider.step = 5
	slider.value = value
	slider.custom_minimum_size = Vector2(360, 32)
	slider.size_flags_horizontal = Control.SIZE_SHRINK_CENTER
	slider.value_changed.connect(_set_slider.bind(key, value_label, text))
	add_content(slider)


func _set_slider(value: float, key: String, value_label: Label, text: String) -> void:
	value_label.text = "%s: %d%%" % [text, int(value)]
	var saved: Dictionary = cli(["settings", "set", "native." + key, "--", str(int(value))])
	if not saved.get("ok", false):
		toast(str(saved.get("error", "Could not save the native setting.")), "error")


func _cycle(key: String, choices: Array) -> void:
	var settings: Dictionary = cli(["settings", "show"]).get("settings", {})
	var native: Dictionary = settings.get("native", {})
	var current: Variant = native.get(key)
	var index := -1
	for position in choices.size():
		if str(choices[position]) == str(current):
			index = position
			break
	if index < 0:
		index = 0
	var next: Variant = choices[(index + 1) % choices.size()]
	_save(key, str(next))


func _toggle(key: String) -> void:
	var settings: Dictionary = cli(["settings", "show"]).get("settings", {})
	var native: Dictionary = settings.get("native", {})
	_save(key, "false" if bool(native.get(key, false)) else "true")


func _save(key: String, value: String) -> void:
	# -- keeps negative FPS values ("monitor" = -1) out of Cobra's flag parser.
	var saved: Dictionary = cli(["settings", "set", "native." + key, "--", value])
	if not saved.get("ok", false):
		toast(str(saved.get("error", "Could not save the native setting.")), "error")
		return
	app.show_native_group(group)


func _fps_label(value: Variant) -> String:
	match int(value):
		-1:
			return "Monitor"
		0:
			return "Unlocked"
		_:
			return str(int(value))


func _scale_label(value: Variant) -> String:
	var scale := int(value)
	return "Auto" if scale <= 0 else "%dx" % scale


func _aspect_label(value: Variant) -> String:
	match int(value):
		1:
			return "73:60"
		2:
			return "4:3"
		3:
			return "16:9"
		4:
			return "Stretch"
		_:
			return "Auto"


func _on_off(value: Variant) -> String:
	return "on" if bool(value) else "off"


func back() -> void:
	app.show_settings()
