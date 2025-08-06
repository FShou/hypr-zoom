# hypr-zoom

`hypr-zoom` is a command-line tool written in Go that smoothly animates the Hyprland cursor zoom-factor changes using a variety of easing functions. It features a daemon-based architecture  uses the `hyprctl` command to adjust the cursor zoom-factor with the ease library for animation interpolation.

## Why?
Hyprland cursor zoom factor changes happen instantly, which can feel odd since Hyprland has cool animations. This little CLI solves that with smooth, customizable zoom animations.

## Features

- **Daemon Architecture**: Runs a background daemon for instant responsiveness and smooth animation queuing
- **Smooth Animations**: Animates cursor zoom-factor using a variety of easing and interpolation functions
- **Relative Targeting**: Support for relative zoom adjustments using `+` and `-` prefixes
- **Animation Queuing**: handles multiple rapid zoom requests
- **Configurable Constraints**: Set minimum and maximum zoom limits
- **Configurable Animation**: Adjustable duration, steps, easing functions, and interpolation methods

## Installation

Grab from release or :
1. Clone the repository:
    ```sh
    git clone https://github.com/FaqihS/hypr-zoom.git
    cd hypr-zoom
    ```

2. Build the project:
    ```sh
    go build -o hypr-zoom
    ```

3. **Run once to initialize the daemon** (the daemon will auto-start on subsequent calls):
    ```sh
    ./hypr-zoom
    ```

## Usage

The `hypr-zoom` command uses a daemon architecture for optimal performance. The daemon automatically starts when needed and handles all zoom animations in the background.

### Command-line Flags

- `-duration`: Duration of the animation in milliseconds (default: 200)
- `-steps`: Number of steps in the animation (default: 50)
- `-easing`: Easing function to use for the animation (default: InOutExpo)
- `-easingOut`: Easing function to use for the zoom-out animation (optional)
- `-target`: Target zoom factor - absolute value or relative with +/- (default: 2.0)
- `-interp`: Interpolation function used for animation (default: Log)
- `-force`: Force target parameter, ignoring current zoom state (default: false)
- `-min`: Minimum zoom factor constraint (default: 1.0)
- `-max`: Maximum zoom factor constraint (default: 10.0)
- `-daemon`: Run in daemon mode (usually not needed - auto-starts)
- `-kill`: Kill the running daemon

### Basic Examples

```sh
# Simple zoom to 1.2x
hypr-zoom -target=1.2

# Smooth zoom with custom easing and duration
hypr-zoom -easing=InOutExpo -duration=300 -target=1.5

# Use different easing for zoom-in vs zoom-out
hypr-zoom -easing=OutBack -easingOut=OutExpo
```

### Relative Zoom Targeting

```sh
# Increase zoom by 0.5x from current level
hypr-zoom -target=+0.5

# Decrease zoom by 1.0x from current level
hypr-zoom -target=-1.0

# Relative adjustments with constraints
hypr-zoom -target=+2.0 -max=3.0  # Won't exceed 3.0x zoom
```

### Daemon Management

```sh
# Kill the daemon (rarely needed - it auto-manages)
hypr-zoom -kill

# Manually start daemon (usually auto-starts)
hypr-zoom -daemon
```

### Advanced Examples

```sh
# Constrained zoom with custom limits
hypr-zoom -target=5.0 -min=1.0 -max=3.0  # Clamped to 3.0

# Fast, snappy animation
hypr-zoom -duration=100 -steps=30 -easing=OutQuart -target=2.0

# Smooth, bouncy animation  
hypr-zoom -duration=600 -steps=150 -easing=OutBack -easingOut=InBack -interp=Linear
```

> [!NOTE]  
> The daemon automatically starts on first use and handles animation queuing. Multiple rapid zoom commands are managed to provide smooth, uninterrupted animations.

> [!WARNING]  
> Adjust duration and steps wisely. Very high step counts or very short durations may impact performance.

### Supported Easing Functions
The following easing functions are supported:

- Linear
- InQuad, OutQuad, InOutQuad
- InCubic, OutCubic, InOutCubic
- InQuart, OutQuart, InOutQuart
- InQuint, OutQuint, InOutQuint
- InSine, OutSine, InOutSine
- InExpo, OutExpo, InOutExpo
- InCirc, OutCirc, InOutCirc
- InBack, OutBack, InOutBack
- InBounce, OutBounce, InOutBounce
- InSquare, OutSquare, InOutSquare

For animation preview [see here](https://github.com/fogleman/ease).

### Supported Interpolation Functions
- Linear
- Log (Logarithmic)

## Architecture

`hypr-zoom` uses a daemon-based architecture for optimal performance:

- **Client Mode**: Each command sends requests to the daemon via Unix socket
- **Daemon Mode**: Background process that handles all animations and maintains state
- **Auto-start**: Daemon automatically starts when needed, no manual management required
- **Animation Queuing**: Multiple requests are queued and managed
- **State Management**: Tracks current zoom level and handles interruptions gracefully

## Showcase

### Default+Linear
```sh
hypr-zoom -interp=Linear
```
https://github.com/user-attachments/assets/261aff62-955f-49e6-9a7b-c5f714389dc4

### InOutCubic
```sh
hypr-zoom -easing=InOutCubic -interp=Linear
```
https://github.com/user-attachments/assets/622d4a4b-b805-495d-8178-ad5e130279c2

### OutBack-InBack
```sh
hypr-zoom -duration=600 -steps=150 -easing=OutBack -easingOut=InBack -interp=Linear
```
https://github.com/user-attachments/assets/de4f2924-b5e8-43a8-9bbf-6f1ac795687c

## Contributing
Contributions are welcome! Please open an issue or submit a pull request for any improvements or bug fixes. Although I'm not a real Go Dev :p

## Acknowledgements
- [fogleman/ease](https://github.com/fogleman/ease) - Easing functions library used in this project
- [Hyprland](https://hyprland.org)
