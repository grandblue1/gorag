package base

type ChunkerService interface {
	SplitText(text string) []string
}
