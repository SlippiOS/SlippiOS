extends RefCounted


const Paths := preload("res://services/paths.gd")

var app


func _init(shell) -> void:
	app = shell


func refresh() -> void:
	app.status = app.cli(["status"])


func needs_setup() -> bool:
	var settings: Dictionary = app.status.get("settings", {})
	return not settings.get("exists", false) or not settings.get("iso_valid", false)


func apps_installed() -> bool:
	if Paths.app_mode():
		return true
	var apps: Dictionary = app.status.get("apps", {})
	return bool(apps.get("installed", false))


func has_valid_isos() -> bool:
	var result: Dictionary = app.cli(["isos"])
	for entry in result.get("isos", []):
		if entry.get("valid", false):
			return true
	return false


func expert_enabled() -> bool:
	var settings: Dictionary = app.cli(["settings", "show"]).get("settings", {})
	return bool(settings.get("expert", {}).get("enabled", false))


func text() -> String:
	var settings: Dictionary = app.status.get("settings", {})
	var login: Dictionary = app.status.get("login", {})
	var dolphin: Dictionary = app.status.get("dolphin", {})
	var game: String = "ready" if settings.get("iso_valid", false) else str(settings.get("iso_reason", "not configured"))
	var account: String = "signed in" if login.get("signed_in", false) else "not signed in"
	var build: String = app.text_value(dolphin.get("build"), "stable")
	var version: String
	if build == "native":
		var native_apps: Dictionary = app.status.get("apps", {}).get("native", {})
		version = "Melee Unlocked %s" % app.text_value(native_apps.get("version"), "not installed")
	elif build == "beta":
		version = "beta %s" % app.text_value(dolphin.get("current"), "not installed")
	else:
		version = "stable %s" % app.text_value(dolphin.get("stable_version"), "not installed")
	var lines := PackedStringArray(["Game: %s" % game, "Login: %s" % account, "Dolphin: %s" % version])
	var os: Dictionary = app.status.get("os", {})
	var os_version: String = app.text_value(os.get("version"), "")
	if os_version != "":
		lines.append("SlippiOS: %s" % os_version)
	return "\n".join(lines)
