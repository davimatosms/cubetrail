"""Settings of dmgbuild for the installer window. The positions match design/instalador/fundo-a.png."""
app = defines["app"]  # noqa: F821, dmgbuild provides it.
background = defines["background"]  # noqa: F821

format = "ULFO"
files = [app]
icon = app + "/Contents/Resources/CubeTrail.icns"  # Of the mounted disk.
symlinks = {"Applications": "/Applications"}
window_rect = ((240, 200), (660, 468))  # 440 of picture and 28 of title bar.
default_view = "icon-view"
icon_size = 112
text_size = 13
icon_locations = {"CubeTrail.app": (170, 168), "Applications": (490, 168)}
# No hide_extensions: it writes Finder data on the app, which breaks its signature.
show_toolbar = show_status_bar = show_tab_view = show_pathbar = show_sidebar = False
