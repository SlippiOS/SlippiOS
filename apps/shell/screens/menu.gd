extends "res://screens/screen.gd"

const Paths := preload("res://services/paths.gd")


func present() -> void:
	clear()
	add_content(_wordmark())
	var settings: Dictionary = app.status.get("settings", {})
	var native: bool = Paths.app_mode() and app.native_build()
	var play_text := "Play"
	if native:
		var native_iso := text_value(settings.get("native_iso"), "")
		play_text = ("Play — %s" % native_iso.get_file()) if native_iso != "" \
			else "Play (no vanilla Melee)"
	else:
		var current := text_value(settings.get("iso_path"), "")
		if current != "":
			play_text = "Play — %s" % current.get_file()
	button(play_text, app.on_play)
	if native:
		button("Game settings", app.show_native_group.bind("video"))
	else:
		if Paths.app_mode():
			button("Controllers", app.show_controllers)
		section("Library")
		button("Melee ROMs", app.show_roms)
		button("Replays", app.show_replays)

	section("System")
	if not native:
		button("Account", app.show_account)
	button("Settings", app.show_settings)
	button("Quit", app.show_quit)

	label(app.status_text(), 0.6)
	focus()


func _wordmark() -> Control:
	var row := HBoxContainer.new()
	row.alignment = BoxContainer.ALIGNMENT_CENTER
	row.add_theme_constant_override("separation", 8)

	var name := Label.new()
	name.text = "Slippi Hub" if Paths.app_mode() else "Slippi"
	name.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	if SlippiTheme.font_wordmark != null:
		name.add_theme_font_override("font", SlippiTheme.font_wordmark)
	name.add_theme_font_size_override("font_size", 56 if Paths.app_mode() else 64)
	name.add_theme_color_override("font_color", SlippiTheme.text)
	row.add_child(name)

	var icon := TextureRect.new()
	icon.texture = load("res://assets/slippi-os-icon.png")
	icon.custom_minimum_size = Vector2(78, 78)
	icon.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	icon.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	icon.texture_filter = CanvasItem.TEXTURE_FILTER_LINEAR_WITH_MIPMAPS
	row.add_child(icon)
	return row


func back() -> void:
	pass
