extends "res://screens/screen.gd"


const CategoryMenu := preload("res://widgets/category_menu.gd")
const Paths := preload("res://services/paths.gd")

static var selected := 0

var _menu: CategoryMenu
var _settings: Dictionary = {}


func _categories() -> Array:
	if Paths.app_mode():
		var dolphin: Dictionary = _settings.get("dolphin", {})
		if str(dolphin.get("build", "stable")) == "native":
			return ["Game"]
		return ["Game", "Advanced"]
	return ["Display & Audio", "Dolphin", "Network", "System", "Advanced"]


func present() -> void:
	clear()
	title("SETTINGS", 44)
	_settings = cli(["settings", "show"]).get("settings", {})
	var categories := _categories()
	if selected >= categories.size():
		selected = 0
	_menu = CategoryMenu.new(app, categories, _build_category, app.show_menu)
	_menu.build(selected)
	_menu.focus_selected()


func _build_category(index: int, menu: CategoryMenu) -> void:
	selected = index
	match str(_categories()[index]):
		"Display & Audio":
			_display_audio(menu)
		"Dolphin", "Game":
			_dolphin(menu)
		"Network":
			_network(menu)
		"System":
			_system(menu)
		"Advanced":
			_advanced(menu)


func _display_audio(menu: CategoryMenu) -> void:
	var display: Dictionary = _settings.get("display", {})
	var audio: Dictionary = _settings.get("audio", {})
	menu.pane_title("Display & Audio")
	menu.pane_button("Display: %s" % _display_label(display), app.show_display)
	menu.pane_button("Audio: %d%%" % int(audio.get("volume", 100)), app.show_audio)
	menu.pane_hint("Changes apply immediately and are saved for the next boot.")


func _dolphin(menu: CategoryMenu) -> void:
	menu.pane_title("Game")
	menu.pane_button("Gameplay and build", app.show_dolphin_group.bind("gameplay"))
	var dolphin: Dictionary = _settings.get("dolphin", {})
	if text_value(dolphin.get("build"), "stable") == "native":
		menu.pane_button("Video", app.show_native_group.bind("video"))
		menu.pane_button("Audio", app.show_native_group.bind("audio"))
		menu.pane_button("Controls", app.show_native_group.bind("controls"))
		menu.pane_button("Game info", app.show_native_group.bind("game"))
		menu.pane_button("Open advanced settings", app.open_native_settings)
		menu.pane_button("Dolphin Graphics (unavailable)", Callable(), true)
		menu.pane_button("Dolphin Audio (unavailable)", Callable(), true)
		menu.pane_button("Dolphin Advanced (unavailable)", Callable(), true)
		menu.pane_hint("Native video and audio settings apply to Melee Unlocked. Dolphin options are disabled.")
		return
	menu.pane_button("Graphics", app.show_dolphin_group.bind("graphics"))
	menu.pane_button("Audio", app.show_dolphin_group.bind("audio"))
	menu.pane_button("Advanced", app.show_dolphin_group.bind("advanced"))
	menu.pane_hint("Dolphin settings and controller assignment.")


func _network(menu: CategoryMenu) -> void:
	var network: Dictionary = _settings.get("network", {})
	menu.pane_title("Network")
	menu.pane_button("Wi-Fi: %s" % text_value(network.get("ssid"), "not connected"), app.show_wifi)
	menu.pane_hint("Ethernet works automatically when a cable is connected.")


func _system(menu: CategoryMenu) -> void:
	menu.pane_title("System")
	menu.pane_button("Update", app.show_update)
	var expert: Dictionary = _settings.get("expert", {})
	if bool(expert.get("enabled", false)):
		var update: Dictionary = _settings.get("update", {})
		menu.pane_button("Release channel: %s" % _channel_label(update), _toggle_channel)
		menu.pane_hint("Dev builds update from the R2 test channel.")
	menu.pane_hint("Install system updates and check the bundled Dolphin build.")


func _advanced(menu: CategoryMenu) -> void:
	var expert: Dictionary = _settings.get("expert", {})
	var expert_on := bool(expert.get("enabled", false))
	menu.pane_title("Advanced")
	menu.pane_button("Expert mode: %s" % ("on" if expert_on else "off"), _toggle_expert)
	menu.pane_hint("Unlocks the terminal, text editor, and Dolphin GUI.")
	if expert_on:
		menu.pane_button("Run setup again", _run_setup)
		menu.pane_button("Expert tools", app.show_expert)


func _display_label(display: Dictionary) -> String:
	var custom := text_value(display.get("custom"), "")
	if custom != "":
		return "custom %s" % custom
	var resolution := text_value(display.get("resolution"), "auto")
	if resolution == "" or resolution == "auto":
		return "auto"
	var rate := text_value(display.get("rate"), "")
	if rate == "":
		rate = text_value(display.get("refresh_hz"), "")
	if rate == "" or rate == "0":
		return resolution
	return "%s @ %s Hz" % [resolution, rate]


func _channel_label(update: Dictionary) -> String:
	return "Dev" if text_value(update.get("channel"), "stable") == "dev" else "Stable"


func _toggle_channel() -> void:
	var update: Dictionary = _settings.get("update", {})
	var current := text_value(update.get("channel"), "stable")
	var next := "dev" if current == "stable" else "stable"
	var saved := cli(["settings", "set", "update.channel", next])
	if not saved.get("ok", false):
		toast(str(saved.get("error", "Could not save the release channel.")), "error")
		app.show_settings()
		return
	toast("Release channel set to %s." % ("Dev" if next == "dev" else "Stable"), "success")
	app.show_settings()


func _toggle_expert() -> void:
	var enabled: bool = app.expert_enabled()
	var saved := cli(["settings", "set", "expert.enabled", "false" if enabled else "true"])
	if not saved.get("ok", false):
		toast(str(saved.get("error", "Could not save expert mode.")), "error")
		app.show_settings()
		return
	toast("Expert mode %s." % ("disabled" if enabled else "enabled"), "success")
	app.show_settings()


func _run_setup() -> void:
	app.show_setup()


func back() -> void:
	app.show_menu()
