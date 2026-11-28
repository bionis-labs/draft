package domain

import "slices"

type Page struct {
	id      PageID
	body    Body
	pinned  bool
	look    Look
	syntax  Syntax
	file    FilePath
	link    Link
	unsaved bool
}

func NewNote(id PageID) Page { return Page{id: id} }

func NewFilePage(id PageID, file FilePath, body Body) Page {
	return Page{id: id, body: body, file: file}
}

func (p Page) AttachedTo(file FilePath) Page {
	p.file = file
	p.link = 0
	p.unsaved = false
	return p
}

func (p Page) ID() PageID { return p.id }

func (p Page) Body() Body { return p.body }

func (p Page) IsPinned() bool { return p.pinned }

func (p Page) IsFile() bool { return !p.file.IsZero() }

func (p Page) File() FilePath { return p.file }

func (p Page) LookOverride() (Look, bool) { return p.look, !p.look.IsZero() }

func (p Page) Syntax() Syntax {
	if p.syntax != 0 {
		return p.syntax
	}
	if p.IsFile() && !p.file.IsProse() {
		return Code
	}
	return Plain
}

func (p Page) SyntaxSetting() (Syntax, bool) { return p.syntax, p.syntax != 0 }

func (p Page) WithSyntax(syntax Syntax) Page {
	p.syntax = syntax
	return p
}

func (p Page) Title() string {
	if p.IsFile() {
		return p.file.Name()
	}
	return p.body.Title()
}

func (p Page) Edit(body Body) Page {
	p.body = body
	return p
}

func (p Page) Pin() Page {
	p.pinned = true
	return p
}

func (p Page) Unpin() Page {
	p.pinned = false
	return p
}

func (p Page) WithLook(look Look) Page {
	p.look = look
	return p
}

func (p Page) WithDefaultLook() Page {
	p.look = Look{}
	return p
}

func PinnedFirst(pages []Page) []Page {
	ordered := slices.Clone(pages)
	slices.SortStableFunc(ordered, func(a, b Page) int {
		switch {
		case a.pinned && !b.pinned:
			return -1
		case !a.pinned && b.pinned:
			return 1
		}
		return 0
	})
	return ordered
}

func FindFilePage(pages []Page, file FilePath) (Page, bool) {
	i := slices.IndexFunc(pages, func(p Page) bool { return p.IsFile() && p.file == file })
	if i < 0 {
		return Page{}, false
	}
	return pages[i], true
}

func MovedOrder(pages []Page, id PageID, step int) ([]PageID, bool) {
	at := slices.IndexFunc(pages, func(p Page) bool { return p.id == id })
	if at < 0 || step == 0 {
		return nil, false
	}
	var group []int
	for i, p := range pages {
		if p.pinned == pages[at].pinned {
			group = append(group, i)
		}
	}
	position := slices.Index(group, at)
	target := position + step
	if target < 0 || target >= len(group) {
		return nil, false
	}
	order := make([]PageID, len(pages))
	inGroup := make([]PageID, len(group))
	for i, p := range pages {
		order[i] = p.id
	}
	for i, at := range group {
		inGroup[i] = order[at]
	}
	moved := slices.Insert(slices.Delete(inGroup, position, position+1), target, id)
	for i, at := range group {
		order[at] = moved[i]
	}
	return order, true
}
