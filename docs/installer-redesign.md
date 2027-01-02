# Installer visual design

The Windows offline and download installers share an original, software-rendered
teal and violet field. Two softly feathered lobes and contour lines move on a
240-frame loop at a nominal 20 Hz. Both respect the Windows client-animation
preference. The offline screen uses translucent GDI-composited panels, a
separately spaced folder picker and action button, and keyboard focus states.
The download window retains a native accessible progress bar.

The offline Windows GUI requests Vulkan presentation first, then OpenGL and
other available presenters, falling back to GDI when initialization or
presentation fails. The field is currently computed on the CPU; selecting a
GPU presenter does not mean the shader executes on the GPU. The standalone
Windows download screen uses GDI. Linux and macOS installers currently use a
terminal interface, so they have no graphical GPU presentation path.

The offline window renders into a client-sized backbuffer, mapping the 720×400
design into device pixels while mapping pointer coordinates back to the same
logical layout. Both Windows windows request per-monitor DPI awareness; the
offline loop detects monitor-DPI changes and rescales the client accordingly.
The download window scales its text and native progress bar to the client.

Automated tests check animation, layout and native Windows rendering. Actual
GPU hardware, monitor transitions, typography and interactive performance still
need manual validation on real Windows systems. Existing PNG and GIF files in
`docs/images` depict older designs, not current screenshots. The source scenes
can be exported as JSON with `magnolia tools/installer/preview.oak`.
