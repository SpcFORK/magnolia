# Installer visual design

The Windows offline and download installers share an original, software-rendered
teal and violet field. Two softly feathered lobes and contour lines move on a
240-frame loop at a nominal 20 Hz. Both respect the Windows client-animation
preference. The offline screen uses translucent GDI-composited panels, a
separately spaced folder picker and action button, and keyboard focus states.
The download window retains a native accessible progress bar.

The shader runs on the CPU and is not a GPU shader. Nominal cadence is not a
measured native frame rate. The source scenes can be exported as JSON with
`magnolia tools/installer/preview.oak`; existing PNG and GIF files in
`docs/images` depict older designs and are **not** current screenshots.

The download window opts into per-monitor DPI awareness, scales text to its
client area, and resizes the progress bar with the window. The offline window
opts into system DPI awareness and sizes its initial client in DPI-scaled
units. Its GUI still scales a 720×400 backbuffer, so text can appear soft at
high DPI and Windows may bitmap-scale it when moved between monitors. Proper
per-monitor, device-resolution rendering remains work to do.

Automated tests check animation and layout, and Windows CI exercises native
GDI pixels and a real window. Neither a headless export nor cross-compilation
proves visual quality, real monitor transitions, or interactive performance;
manual Windows testing at multiple DPI settings is still needed. Linux and
macOS installers currently use a terminal interface rather than this GUI.

The offline GUI requests Vulkan presentation first, then OpenGL and other
available Windows presenters, falling back to GDI when a backend cannot be
initialized or fails while presenting. The fragment field itself is currently
computed on the CPU and the controls are painted into a GDI backbuffer before
presentation; selecting Vulkan/OpenGL is not proof that the shader is running
on the GPU. The standalone download screen still uses GDI, and the terminal
installers on Linux/macOS have no GPU presentation path. Native GPU testing is
needed: library presence and a selected backend alone do not prove successful
presentation or hardware acceleration.
