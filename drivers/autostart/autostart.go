package autostart

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/bionis-labs/draft/domain"
)

const (
	label      = "com.bionislabs.draft"
	folderMode = 0o755
	fileMode   = 0o644
)

type Launcher struct {
	home       string
	executable string
	goos       string
}

func New(home, executable, goos string) *Launcher {
	return &Launcher{home: home, executable: executable, goos: goos}
}

func (l *Launcher) target() (path, content string, supported bool) {
	switch l.goos {
	case "darwin":
		return filepath.Join(l.home, "Library", "LaunchAgents", label+".plist"), l.plist(), true
	case "linux":
		return filepath.Join(l.home, ".config", "autostart", "draft.desktop"), l.desktopEntry(), true
	}
	return "", "", false
}

func (l *Launcher) plist() string {
	escaped := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(l.executable)
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + label + `</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + escaped + `</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`
}

func (l *Launcher) desktopEntry() string {
	quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`).Replace(l.executable)
	return "[Desktop Entry]\nType=Application\nName=Draft\nExec=\"" + quoted + "\"\nX-GNOME-Autostart-enabled=true\n"
}

func (l *Launcher) Enabled(_ context.Context) (bool, error) {
	path, content, supported := l.target()
	if !supported {
		return false, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("autostart: read %s: %w", path, err)
	}
	return string(data) == content, nil
}

func (l *Launcher) Set(_ context.Context, on bool) error {
	path, content, supported := l.target()
	if !supported {
		if on {
			return domain.NewValidationError("launch at login", "is not available on this system yet")
		}
		return nil
	}
	if !on {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("autostart: remove %s: %w", path, err)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), folderMode); err != nil {
		return fmt.Errorf("autostart: create %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), fileMode); err != nil {
		return fmt.Errorf("autostart: write %s: %w", path, err)
	}
	return nil
}
