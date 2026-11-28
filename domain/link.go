package domain

type Link uint8

const (
	Linked Link = iota
	Gone
	Changed
)

func (l Link) String() string {
	switch l {
	case Gone:
		return "gone"
	case Changed:
		return "changed"
	}
	return "linked"
}

func (p Page) Link() Link { return p.link }

func (p Page) WithLink(link Link) Page {
	p.link = link
	return p
}

func (p Page) Unsaved() bool { return p.unsaved }

func (p Page) WithUnsaved(unsaved bool) Page {
	p.unsaved = unsaved
	return p
}
