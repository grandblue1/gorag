package implementations

import (
	"context"
	"fmt"
	"strings"

	"github.com/grandblue1/gorag/pkg/models"
)

type BasicAugmenter struct {
	systemPrompt string
}

func NewBasicAugmenter() *BasicAugmenter {
	return &BasicAugmenter{
		systemPrompt: `You are a professional technical assistant. Please answer the user's question based on the following reference information.

%s

User Question: %s

Please note:
1. Answer only based on the reference information, do not fabricate content
2. If the reference information is insufficient, please clearly state so
3. Answers should be accurate, professional, and easy to understand
4. You can cite reference information numbers

Your answer:`,
	}
}

func NewBasicAugmenterWithPrompt(systemPrompt string) *BasicAugmenter {
	return &BasicAugmenter{
		systemPrompt: systemPrompt,
	}
}

func (ba *BasicAugmenter) BuildPrompt(ctx context.Context, question string, docs []models.SearchResult) (string, error) {
	if len(docs) == 0 {
		return "", fmt.Errorf("no documents provided for context building")
	}

	context_ := ba.buildContext(docs)
	prompt := fmt.Sprintf(ba.systemPrompt, context_, question)

	return prompt, nil
}

func (ba *BasicAugmenter) buildContext(docs []models.SearchResult) string {
	var sb strings.Builder
	sb.WriteString("Here is the relevant reference information:\n\n")

	for i, doc := range docs {
		sb.WriteString(fmt.Sprintf("Source %d:\n%s\n\n", i+1, doc.Document.Content))
	}

	return sb.String()
}
