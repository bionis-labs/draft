package desktop

import (
	"github.com/bionis-labs/draft/usecases/capture"
	"github.com/bionis-labs/draft/usecases/notebook"
	"github.com/bionis-labs/draft/usecases/themes"
	"github.com/bionis-labs/draft/usecases/transform"
	"github.com/bionis-labs/draft/usecases/trash"
)

type Page struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	Pinned  bool   `json:"pinned"`
	Look    string `json:"look"`
	Syntax  string `json:"syntax"`
	File    string `json:"file"`
	Link    string `json:"link"`
	Unsaved bool   `json:"unsaved"`
}

type Summary struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Pinned  bool   `json:"pinned"`
	Look    string `json:"look"`
	Syntax  string `json:"syntax"`
	Preview string `json:"preview"`
	File    string `json:"file"`
	Link    string `json:"link"`
}

type Destroyed struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	DaysLeft int    `json:"daysLeft"`
	File     string `json:"file"`
}

func pageOf(view capture.PageView) Page {
	return Page{
		ID:      view.ID,
		Title:   view.Title,
		Body:    view.Body,
		Pinned:  view.Pinned,
		Look:    view.Look,
		Syntax:  view.Syntax,
		File:    view.File,
		Link:    view.Link,
		Unsaved: view.Unsaved,
	}
}

func summaryOf(summary notebook.Summary) Summary {
	return Summary{
		ID:      summary.ID,
		Title:   summary.Title,
		Pinned:  summary.Pinned,
		Look:    summary.Look,
		Syntax:  summary.Syntax,
		Preview: summary.Preview,
		File:    summary.File,
		Link:    summary.Link,
	}
}

func summariesOf(summaries []notebook.Summary) []Summary {
	wire := make([]Summary, 0, len(summaries))
	for _, summary := range summaries {
		wire = append(wire, summaryOf(summary))
	}
	return wire
}

func destroyedOf(views []trash.DestroyedView) []Destroyed {
	wire := make([]Destroyed, 0, len(views))
	for _, view := range views {
		wire = append(wire, Destroyed{ID: view.ID, Title: view.Title, DaysLeft: view.DaysLeft, File: view.File})
	}
	return wire
}

type Format struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Keywords    string `json:"keywords"`
	Description string `json:"description"`
	Scope       string `json:"scope"`
	Effect      string `json:"effect"`
}

type FormatResult struct {
	Text string `json:"text"`
	Note string `json:"note"`
}

func formatsOf(formats []transform.Format) []Format {
	wire := make([]Format, 0, len(formats))
	for _, f := range formats {
		wire = append(wire, Format{
			ID: f.ID, Label: f.Label, Keywords: f.Keywords, Description: f.Description,
			Scope: string(f.Scope), Effect: string(f.Effect),
		})
	}
	return wire
}

type Theme struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Base   string            `json:"base"`
	Scheme string            `json:"scheme"`
	Font   string            `json:"font"`
	Colors map[string]string `json:"colors"`
}

type ThemeProblem struct {
	File   string `json:"file"`
	Reason string `json:"reason"`
}

type ThemeList struct {
	Themes   []Theme        `json:"themes"`
	Problems []ThemeProblem `json:"problems"`
}

func themeListOf(listing themes.Listing) ThemeList {
	list := ThemeList{Themes: make([]Theme, len(listing.Themes)), Problems: make([]ThemeProblem, len(listing.Problems))}
	for i, theme := range listing.Themes {
		list.Themes[i] = Theme{ID: theme.ID, Name: theme.Name, Base: theme.Base, Scheme: theme.Scheme, Font: theme.Font, Colors: theme.Colors}
	}
	for i, problem := range listing.Problems {
		list.Problems[i] = ThemeProblem{File: problem.File, Reason: problem.Reason}
	}
	return list
}

type Summon struct {
	Center string `json:"center"`
	Slab   string `json:"slab"`
}
