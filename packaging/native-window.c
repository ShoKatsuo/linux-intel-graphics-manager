#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
#include <glib-unix.h>
#include <signal.h>
#include <sys/prctl.h>
#include <unistd.h>
#include <stdio.h>
#include <string.h>

typedef struct {
    GtkWidget *window;
    const char *url;
    GtkStatusIcon *tray;
} Window;

static gboolean activate_window(gpointer data) {
    Window *view = data;
    gtk_window_present(GTK_WINDOW(view->window));
    return G_SOURCE_CONTINUE;
}

static void tray_activate(GtkStatusIcon *icon, gpointer data) {
    (void)icon;
    activate_window(data);
}

static gboolean toggle_tray(gpointer data) {
    Window *view = data;
    if (view->tray) gtk_status_icon_set_visible(view->tray, !gtk_status_icon_get_visible(view->tray));
    return G_SOURCE_CONTINUE;
}

static gboolean stop_window(gpointer data) {
    Window *view = data;
    gtk_widget_destroy(view->window);
    return G_SOURCE_REMOVE;
}

static gboolean navigation(WebKitWebView *web, WebKitPolicyDecision *decision,
                           WebKitPolicyDecisionType type, gpointer data) {
    (void)web;
    Window *view = data;
    if (type == WEBKIT_POLICY_DECISION_TYPE_NEW_WINDOW_ACTION) {
        webkit_policy_decision_ignore(decision);
        return TRUE;
    }
    if (type == WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION) {
        WebKitNavigationAction *action = webkit_navigation_policy_decision_get_navigation_action(
            WEBKIT_NAVIGATION_POLICY_DECISION(decision));
        const char *uri = webkit_uri_request_get_uri(webkit_navigation_action_get_request(action));
        if (g_strcmp0(uri, view->url) != 0) {
            webkit_policy_decision_ignore(decision);
            return TRUE;
        }
    }
    return FALSE;
}

static gboolean deny_permission(WebKitWebView *web, WebKitPermissionRequest *request, gpointer data) {
    (void)web; (void)data;
    webkit_permission_request_deny(request);
    return TRUE;
}

static gboolean suppress_menu(WebKitWebView *web, WebKitContextMenu *menu,
                              GdkEvent *event, WebKitHitTestResult *hit, gpointer data) {
    (void)web; (void)menu; (void)event; (void)hit; (void)data;
    return TRUE;
}


int main(int argc, char **argv) {
    if (argc != 3 || getuid() == 0 || !g_str_has_prefix(argv[2], "http://127.0.0.1:")) return 2;
    const char *role = argv[1];
    if (strcmp(role, "installer") && strcmp(role, "manager")) return 2;
    pid_t parent = getppid();
    if (parent == 1 || prctl(PR_SET_PDEATHSIG, SIGTERM) || getppid() != parent) return 2;
    const gboolean installer = !strcmp(role, "installer");
    const char *identity = installer ? "intel-graphics-installer" : "intel-graphics-manager";
    const char *title = installer ? "Graphics Driver Installer" : "Graphics Software — Intel graphics";
    g_set_prgname(identity);
    g_set_application_name(title);
    if (!gtk_init_check(NULL, NULL)) return 3;
    Window view = {gtk_window_new(GTK_WINDOW_TOPLEVEL), argv[2], NULL};
    gtk_window_set_title(GTK_WINDOW(view.window), title);
    gtk_window_set_default_size(GTK_WINDOW(view.window), 1000, 720);
    gtk_window_set_wmclass(GTK_WINDOW(view.window), identity, identity);
    gtk_window_set_icon_name(GTK_WINDOW(view.window), installer ? "intel-graphics-assistant-community" : "intel-graphics-software-community");
    g_signal_connect(view.window, "destroy", G_CALLBACK(gtk_main_quit), NULL);
    WebKitWebContext *context = webkit_web_context_new_ephemeral();
    webkit_web_context_set_network_proxy_settings(context, WEBKIT_NETWORK_PROXY_MODE_NO_PROXY, NULL);
    GtkWidget *web = webkit_web_view_new_with_context(context);
    g_object_unref(context);
    WebKitSettings *settings = webkit_web_view_get_settings(WEBKIT_WEB_VIEW(web));
    webkit_settings_set_enable_developer_extras(settings, FALSE);
    webkit_settings_set_hardware_acceleration_policy(settings, WEBKIT_HARDWARE_ACCELERATION_POLICY_NEVER);
    g_signal_connect(web, "decide-policy", G_CALLBACK(navigation), &view);
    g_signal_connect(web, "permission-request", G_CALLBACK(deny_permission), NULL);
    g_signal_connect(web, "context-menu", G_CALLBACK(suppress_menu), NULL);
    gtk_container_add(GTK_CONTAINER(view.window), web);
    g_unix_signal_add(SIGUSR1, activate_window, &view);
    if (!installer) {
        view.tray = gtk_status_icon_new_from_icon_name("intel-graphics-software-community");
        gtk_status_icon_set_tooltip_text(view.tray, title);
        gtk_status_icon_set_visible(view.tray, g_strcmp0(g_getenv("GRAPHICS_TRAY"), "1") == 0);
        g_signal_connect(view.tray, "activate", G_CALLBACK(tray_activate), &view);
        g_unix_signal_add(SIGUSR2, toggle_tray, &view);
    }
    g_unix_signal_add(SIGTERM, stop_window, &view);
    webkit_web_view_load_uri(WEBKIT_WEB_VIEW(web), view.url);
    gtk_widget_show_all(view.window);
    puts("READY");
    fflush(stdout);
    gtk_main();
    if (view.tray) g_object_unref(view.tray);
    return 0;
}
