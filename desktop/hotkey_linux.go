//go:build linux

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>

extern void sparrowHotkeyPressed(void);

// Runs before the web view sees the key, so the combination works on any page the window shows, including an
// identity provider's sign-in page that has none of the app's scripts.
static gboolean sparrow_key_press(GtkWidget *w, GdkEventKey *ev, gpointer data) {
	GdkModifierType want = GDK_CONTROL_MASK | GDK_MOD1_MASK | GDK_SHIFT_MASK;
	if ((ev->state & want) == want && gdk_keyval_to_lower(ev->keyval) == GDK_KEY_r) {
		sparrowHotkeyPressed();
		return TRUE;
	}
	return FALSE;
}

static gboolean sparrow_hook_windows(gpointer data) {
	GList *wins = gtk_window_list_toplevels();
	for (GList *l = wins; l != NULL; l = l->next) {
		GObject *w = G_OBJECT(l->data);
		if (g_object_get_data(w, "sparrow-hotkey") == NULL) {
			g_object_set_data(w, "sparrow-hotkey", GINT_TO_POINTER(1));
			g_signal_connect(w, "key-press-event", G_CALLBACK(sparrow_key_press), NULL);
		}
	}
	g_list_free(wins);
	return G_SOURCE_REMOVE;
}

static void sparrow_install_hotkey(void) {
	g_idle_add(sparrow_hook_windows, NULL);
}
*/
import "C"

import "sync/atomic"

var hotkeyApp atomic.Pointer[App]

// installHotkey hooks Ctrl+Alt+Shift+R on the app window at the GTK level. Call it once the window exists.
func installHotkey(a *App) {
	hotkeyApp.Store(a)
	C.sparrow_install_hotkey()
}

//export sparrowHotkeyPressed
func sparrowHotkeyPressed() {
	if a := hotkeyApp.Load(); a != nil {
		go a.EscapeHotkey() // never block the GTK main loop
	}
}
