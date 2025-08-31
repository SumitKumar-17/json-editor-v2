# JSON Editor

A terminal-based JSON editor built with Go and Bubble Tea.
![Terminal-based JSON editor demo](./image.png)


## Features

- Navigate JSON structures with keyboard controls
- Edit values in place
- Insert new keys
- Delete keys
- Save changes to file
- Syntax highlighting
- Path navigation

## Installation

Make sure you have Go installed (version 1.16 or higher).

```bash
git clone <repository-url>
cd json-editor
go build -o json-editor .
```

## Usage

```bash
./json-editor [filename]
```

If no filename is provided, the editor will start with an empty JSON object.

### Keyboard Controls

#### Navigation Mode
- `j` or `↓` - Move down
- `k` or `↑` - Move up
- `h` or `←` - Move out to parent
- `l` or `→` - Move into selected object/array
- `e` - Edit selected value
- `i` - Insert new key/value
- `d` - Delete selected key/value
- `s` - Save to file
- `?` - Show help
- `q` or `Ctrl+C` - Quit

#### Edit/Insert Mode
- `Enter` - Confirm
- `Esc` - Cancel

#### Delete/Save Confirmation
- `y` - Confirm
- `n` or `Esc` - Cancel

## Example

```bash
./json-editor sample.json
```

This will open the sample.json file in the editor.