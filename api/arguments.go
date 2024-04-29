package nando

type Argument struct {
	Name        string
	Description string
	Required    bool
	ReturnType  NandoType
}
