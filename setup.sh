#!/usr/bin/env bash
set -euo pipefail

# Root directory
PROJECT="lastty"

# Directory structure
DIRS=(
  "$PROJECT/cmd/rubyterm"
  "$PROJECT/internal/config"
  "$PROJECT/internal/renderer/shaders"
  "$PROJECT/internal/terminal"
  "$PROJECT/internal/ui"
  "$PROJECT/internal/ruby"
  "$PROJECT/pkg/rubyterm"
  "$PROJECT/assets/shaders"
  "$PROJECT/assets/themes"
  "$PROJECT/assets/fonts"
  "$PROJECT/examples/config"
  "$PROJECT/docs"
  "$PROJECT/scripts"
)

# Files to create
FILES=(
  "$PROJECT/cmd/rubyterm/main.go"
  "$PROJECT/internal/config/parser.go"
  "$PROJECT/internal/config/ruby.go"
  "$PROJECT/internal/renderer/opengl.go"
  "$PROJECT/internal/renderer/font.go"
  "$PROJECT/internal/renderer/text.go"
  "$PROJECT/internal/terminal/emulator.go"
  "$PROJECT/internal/terminal/parser.go"
  "$PROJECT/internal/terminal/pty.go"
  "$PROJECT/internal/ui/window.go"
  "$PROJECT/internal/ui/tabs.go"
  "$PROJECT/internal/ui/panes.go"
  "$PROJECT/internal/ruby/runtime.go"
  "$PROJECT/internal/ruby/bindings.go"
  "$PROJECT/internal/ruby/api.go"
  "$PROJECT/pkg/rubyterm/api.go"
)

echo "Creating project directories..."
for dir in "${DIRS[@]}"; do
  mkdir -p "$dir"
done

echo "Creating files..."
for file in "${FILES[@]}"; do
  if [[ ! -f "$file" ]]; then
    touch "$file"
    echo "// $file" >> "$file"
  fi
done

echo "✅ Lastty project structure created successfully."
