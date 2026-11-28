package desktop

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/bionis-labs/draft/usecases/capture"
	"github.com/bionis-labs/draft/usecases/files"
	"github.com/bionis-labs/draft/usecases/notebook"
	"github.com/bionis-labs/draft/usecases/settings"
	"github.com/bionis-labs/draft/usecases/themes"
	"github.com/bionis-labs/draft/usecases/transform"
	"github.com/bionis-labs/draft/usecases/trash"
)

type Pages struct {
	capture   *capture.Service
	notebook  *notebook.Service
	trash     *trash.Service
	files     *files.Service
	settings  *settings.Service
	themes    *themes.Service
	transform *transform.Service
	failures  failures
	dim       atomic.Pointer[dimmer]
	panel     atomic.Pointer[panel]
	summoner  atomic.Pointer[summoner]
}

func NewPages(opts Options) *Pages {
	return &Pages{
		capture:   opts.Capture,
		notebook:  opts.Notebook,
		trash:     opts.Trash,
		files:     opts.Files,
		settings:  opts.Settings,
		themes:    opts.Themes,
		transform: opts.Transform,
		failures:  failures{logger: opts.Logger},
	}
}

func (p *Pages) List(ctx context.Context) ([]Summary, error) {
	summaries, err := p.notebook.List(ctx)
	if err != nil {
		return nil, p.failures.userFacing("list", err)
	}
	return summariesOf(summaries), nil
}

func (p *Pages) Read(ctx context.Context, id string) (Page, error) {
	view, err := p.capture.Read(ctx, id)
	if err != nil {
		return Page{}, p.failures.userFacing("read", err)
	}
	return pageOf(view), nil
}

func (p *Pages) NewPage(ctx context.Context) (Page, error) {
	view, err := p.capture.NewPage(ctx)
	if err != nil {
		return Page{}, p.failures.userFacing("new page", err)
	}
	return pageOf(view), nil
}

func (p *Pages) Edit(ctx context.Context, id, body string) (Page, error) {
	view, err := p.capture.Edit(ctx, capture.EditInput{PageID: id, Body: body})
	if err != nil {
		return Page{}, p.failures.userFacing("edit", err)
	}
	return pageOf(view), nil
}

func (p *Pages) Pin(ctx context.Context, id string) (Summary, error) {
	summary, err := p.notebook.Pin(ctx, id)
	if err != nil {
		return Summary{}, p.failures.userFacing("pin", err)
	}
	return summaryOf(summary), nil
}

func (p *Pages) Unpin(ctx context.Context, id string) (Summary, error) {
	summary, err := p.notebook.Unpin(ctx, id)
	if err != nil {
		return Summary{}, p.failures.userFacing("unpin", err)
	}
	return summaryOf(summary), nil
}

func (p *Pages) SetLook(ctx context.Context, id, look string) (Summary, error) {
	summary, err := p.notebook.SetLook(ctx, notebook.SetLookInput{PageID: id, Look: look})
	if err != nil {
		return Summary{}, p.failures.userFacing("set look", err)
	}
	return summaryOf(summary), nil
}

func (p *Pages) Destroy(ctx context.Context, id string) error {
	return p.failures.userFacing("destroy", p.trash.Destroy(ctx, id))
}

func (p *Pages) Restore(ctx context.Context, id string) error {
	return p.failures.userFacing("restore", p.trash.Restore(ctx, id))
}

func (p *Pages) Destroyed(ctx context.Context) ([]Destroyed, error) {
	views, err := p.trash.Destroyed(ctx)
	if err != nil {
		return nil, p.failures.userFacing("destroyed", err)
	}
	return destroyedOf(views), nil
}

func (p *Pages) OpenFile(ctx context.Context, path string) (Page, error) {
	view, err := p.files.Open(ctx, files.OpenInput{Path: path})
	if err != nil {
		return Page{}, p.failures.userFacing("open file", err)
	}
	return pageOf(view), nil
}

func (p *Pages) DefaultLook(ctx context.Context) (string, error) {
	look, err := p.settings.DefaultLook(ctx)
	if err != nil {
		return "", p.failures.userFacing("default look", err)
	}
	return look, nil
}

func (p *Pages) SetDefaultLook(ctx context.Context, look string) (string, error) {
	saved, err := p.settings.SetDefaultLook(ctx, look)
	if err != nil {
		return "", p.failures.userFacing("set default look", err)
	}
	return saved, nil
}

func (p *Pages) Themes(ctx context.Context) (ThemeList, error) {
	listing, err := p.themes.List(ctx)
	if err != nil {
		return ThemeList{}, p.failures.userFacing("themes", err)
	}
	return themeListOf(listing), nil
}

func (p *Pages) Formats(context.Context) []Format {
	return formatsOf(p.transform.Formats())
}

func (p *Pages) RunFormat(ctx context.Context, id, text string) (FormatResult, error) {
	result, err := p.transform.Run(ctx, transform.RunInput{ID: id, Text: text})
	if err != nil {
		return FormatResult{}, p.failures.userFacing("run format", err)
	}
	return FormatResult{Text: result.Text, Note: result.Note}, nil
}

func (p *Pages) DetectLanguage(_ context.Context, file, text string) string {
	return transform.Detect(transform.DetectInput{File: file, Text: text})
}

func (p *Pages) SetSyntax(ctx context.Context, id, syntax string) (Summary, error) {
	summary, err := p.notebook.SetSyntax(ctx, notebook.SetSyntaxInput{PageID: id, Syntax: syntax})
	if err != nil {
		return Summary{}, p.failures.userFacing("set syntax", err)
	}
	return summaryOf(summary), nil
}

func (p *Pages) Find(ctx context.Context, query string) ([]Summary, error) {
	summaries, err := p.notebook.Find(ctx, query)
	if err != nil {
		return nil, p.failures.userFacing("find", err)
	}
	return summariesOf(summaries), nil
}

func (p *Pages) Duplicate(ctx context.Context, id string) (Page, error) {
	view, err := p.capture.Duplicate(ctx, id)
	if err != nil {
		return Page{}, p.failures.userFacing("duplicate", err)
	}
	return pageOf(view), nil
}

func (p *Pages) TakeDisk(ctx context.Context, id string) (Page, error) {
	view, err := p.files.TakeDisk(ctx, id)
	if err != nil {
		return Page{}, p.failures.userFacing("take disk", err)
	}
	return pageOf(view), nil
}

func (p *Pages) SaveFile(ctx context.Context, id, body string) (Page, error) {
	view, err := p.files.Save(ctx, files.SaveInput{PageID: id, Body: body})
	if err != nil {
		return Page{}, p.failures.userFacing("save file", err)
	}
	return pageOf(view), nil
}

func (p *Pages) Overwrite(ctx context.Context, id, body string) (Page, error) {
	view, err := p.files.Overwrite(ctx, files.OverwriteInput{PageID: id, Body: body})
	if err != nil {
		return Page{}, p.failures.userFacing("overwrite", err)
	}
	return pageOf(view), nil
}

func (p *Pages) SaveAs(ctx context.Context, id, body string) (*Page, error) {
	app := application.Get()
	dialog := app.Dialog.SaveFile().SetMessage("Save this page as a file").SetButtonText("Save").CanCreateDirectories(true).SetFilename(suggestedName(body))
	if window, ok := app.Window.GetByName(windowName); ok {
		dialog.AttachToWindow(window)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		p.failures.logger.Error("save dialog failed", "error", err)
		return nil, errors.New(messagePicker)
	}
	if path == "" {
		return nil, nil
	}
	view, err := p.files.SaveAs(ctx, files.SaveAsInput{PageID: id, Body: body, Path: path})
	if err != nil {
		return nil, p.failures.userFacing("save as", err)
	}
	saved := pageOf(view)
	return &saved, nil
}

func (p *Pages) PickFiles() ([]string, error) {
	app := application.Get()
	dialog := app.Dialog.OpenFile().SetTitle("Open files").CanChooseFiles(true).CanChooseDirectories(false)
	if window, ok := app.Window.GetByName(windowName); ok {
		dialog.AttachToWindow(window)
	}
	paths, err := dialog.PromptForMultipleSelection()
	if err != nil {
		p.failures.logger.Error("file picker failed", "error", err)
		return nil, errors.New(messagePicker)
	}
	return paths, nil
}

func (p *Pages) MovePage(ctx context.Context, id string, step int) ([]Summary, error) {
	if err := p.notebook.Move(ctx, notebook.MoveInput{PageID: id, Step: step}); err != nil {
		return nil, p.failures.userFacing("move page", err)
	}
	return p.List(ctx)
}

func (p *Pages) SetAlwaysOnTop(on bool) bool {
	if d := p.dim.Load(); d != nil {
		d.setOnTop(on)
	}
	return on
}

func (p *Pages) SummonShortcuts(ctx context.Context) (Summon, error) {
	summon, err := p.settings.SummonShortcuts(ctx)
	if err != nil {
		return Summon{}, p.failures.userFacing("summon shortcuts", err)
	}
	return Summon(summon), nil
}

func (p *Pages) SetSummonShortcut(ctx context.Context, which, shortcut string) (Summon, error) {
	before, err := p.settings.SummonShortcuts(ctx)
	if err != nil {
		return Summon{}, p.failures.userFacing("summon shortcuts", err)
	}
	after, err := p.settings.SetSummonShortcut(ctx, settings.SetShortcutInput{Which: which, Shortcut: shortcut})
	if err != nil {
		return Summon{}, p.failures.userFacing("set summon shortcut", err)
	}
	return p.applySummon(ctx, before, after)
}

func (p *Pages) ResetSummonShortcuts(ctx context.Context) (Summon, error) {
	before, err := p.settings.SummonShortcuts(ctx)
	if err != nil {
		return Summon{}, p.failures.userFacing("summon shortcuts", err)
	}
	after, err := p.settings.ResetSummonShortcuts(ctx)
	if err != nil {
		return Summon{}, p.failures.userFacing("reset summon shortcuts", err)
	}
	return p.applySummon(ctx, before, after)
}

func (p *Pages) applySummon(ctx context.Context, before, after settings.Summon) (Summon, error) {
	summoning := p.summoner.Load()
	if summoning == nil {
		return Summon(after), nil
	}
	if err := summoning.apply(after); err != nil {
		p.failures.logger.Warn("summon shortcut refused", "error", err)
		_ = summoning.apply(before)
		for _, view := range []struct{ name, keys string }{{settings.Center, before.Center}, {settings.Slab, before.Slab}} {
			_, _ = p.settings.SetSummonShortcut(ctx, settings.SetShortcutInput{Which: view.name, Shortcut: view.keys})
		}
		return Summon{}, errors.New(messageShortcutTaken)
	}
	return Summon(after), nil
}

func (p *Pages) LaunchAtLogin(ctx context.Context) (bool, error) {
	on, err := p.settings.LaunchAtLogin(ctx)
	if err != nil {
		return false, p.failures.userFacing("launch at login", err)
	}
	return on, nil
}

func (p *Pages) SetLaunchAtLogin(ctx context.Context, on bool) (bool, error) {
	saved, err := p.settings.SetLaunchAtLogin(ctx, on)
	if err != nil {
		return false, p.failures.userFacing("set launch at login", err)
	}
	return saved, nil
}

func (p *Pages) SetDimmed(on bool) bool {
	if d := p.dim.Load(); d != nil {
		d.setWanted(on)
	}
	return on
}

func (p *Pages) HidePanel() {
	if panel := p.panel.Load(); panel != nil {
		panel.hide()
	}
}

const suggestedNameLimit = 60

func suggestedName(body string) string {
	title, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	title = strings.TrimSpace(strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < ' ' {
			return ' '
		}
		return r
	}, title))
	if runes := []rune(title); len(runes) > suggestedNameLimit {
		title = strings.TrimSpace(string(runes[:suggestedNameLimit]))
	}
	if title == "" {
		title = "Untitled"
	}
	return title + ".txt"
}
