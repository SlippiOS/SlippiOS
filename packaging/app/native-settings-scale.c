// Force Melee Unlocked's standalone settings window to start at the scaled
// size. Its Linux window code only checks the drawable size once, before KWin
// applies a window rule, so a resized window keeps the 1x layout. The app
// loader only preloads this for `melee_source --settings-window`.
#define _GNU_SOURCE
#include <dlfcn.h>
#include <stdlib.h>
#include <string.h>

typedef void *(*create_window_fn)(const char *, int, int, int, int, unsigned int);

void *SDL_CreateWindow(const char *title, int x, int y, int w, int h, unsigned int flags)
{
	static create_window_fn real;
	if (!real)
		real = (create_window_fn)dlsym(RTLD_NEXT, "SDL_CreateWindow");
	if (title && strcmp(title, "Melee Unlocked settings") == 0) {
		const char *scale = getenv("SLIPPIOS_NATIVE_SETTINGS_SCALE");
		double factor = scale ? atof(scale) : 1.0;
		if (factor > 1.0 && factor <= 4.0) {
			w = (int)(w * factor + 0.5);
			h = (int)(h * factor + 0.5);
		}
	}
	return real(title, x, y, w, h, flags);
}
