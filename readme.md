# Pomodoro

A simple and efficient desktop application for time management using the Pomodoro technique. Developed in **Go** using the **Fyne** graphical toolkit.

## Features

* **Predefined Cycles:** 25-minute focus sessions and 5-minute break intervals.
* **Intuitive Interface:** Simple controls to start, pause, skip cycles, and reset the timer.
* **Adaptive Design:** Native support for system light and dark themes.
* **Lightweight & Independent:** Runs as a native desktop binary.

## Technologies

* [Go](https://go.dev/) (Programming Language)
* [Fyne](https://fyne.io/) (GUI Toolkit)

## Installation and Execution

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/thawan-xyz/pomodoro
    cd pomodoro
    ```

2.  **Install module dependencies:**
    ```bash
    go mod tidy
    ```

3.  **Run the application:**
    ```bash
    go run main.go
    ```

4.  **Build for production (optional):**
    ```bash
    # For Linux/macOS
    go build -ldflags="-s -w" -o pomodoro .

    # For Windows
    go build -ldflags="-s -w" -o pomodoro.exe .
    ```

## Usage

* **Play/Pause:** Starts or interrupts the countdown.
* **Skip:** Manually toggles between Focus and Break modes.
* **Reset:** Restarts the current cycle to the default focus time.