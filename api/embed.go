package nando

type EmbedAuthor struct {
	Author     string // author name
	AuthorURl  string // url for field if needed
	AuthorIcon string // url to icon
}

type Body struct {
	Title    string
	Content  string
	TitleURL string
}
type Footer struct {
	Text       string
	FooterIcon string // url
	Time       string //optional
}

type Field struct {
	Title   string
	Content string
}

type Embed struct {
	author EmbedAuthor
	body   Body
	footer Footer
	fields []Field
}
