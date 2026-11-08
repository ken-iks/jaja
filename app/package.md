The app is the core entrypoint for the jaja terminal application. Its it sets the architecture for the parent child relationships between components.

## Coordinates
Its important to remember that the convention is for childrent to render at ABSOLUTE coordinates bounded within their own personal utils.TerminalArea. As such parents render their child components at (0,0)