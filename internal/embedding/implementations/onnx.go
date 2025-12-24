package implementations

import (
	"context"
	"fmt"

	"github.com/grandblue1/gorag/pkg/models"
	"github.com/sugarme/tokenizer"
	"github.com/sugarme/tokenizer/pretrained"
	ort "github.com/yalue/onnxruntime_go"
)

type OnnxEmbeddings struct {
	sessionPool chan *ort.DynamicAdvancedSession
	tokenizer   *tokenizer.Tokenizer
}

// NewOnnxEmbeddings initializes a new OnnxEmbeddings instance with the given model and tokenizer paths.
func NewOnnxEmbeddings(modelPath, tokenizerPath string, poolsNum int) (*OnnxEmbeddings, error) {
	tk, err := pretrained.FromFile(tokenizerPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load tokenizer: %v", err)
	}
	ort.SetSharedLibraryPath("/usr/lib/libonnxruntime.so")

	err = ort.InitializeEnvironment()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize onnx: %v", err)
	}

	sessionPool := make(chan *ort.DynamicAdvancedSession, poolsNum)
	inputNames := []string{"input_ids", "token_type_ids", "attention_mask"}
	outputNames := []string{"last_hidden_state"}
	for i := 0; i < poolsNum; i++ {
		session, err := ort.NewDynamicAdvancedSession(
			modelPath,
			inputNames,
			outputNames,
			nil,
		)
		if err != nil {
			close(sessionPool)
			for s := range sessionPool {
				s.Destroy()
			}
			return nil, fmt.Errorf("failed to load ONNX model %d: %v", i, err)
		}

		sessionPool <- session
	}

	return &OnnxEmbeddings{
		sessionPool: sessionPool,
		tokenizer:   tk,
	}, nil
}

// GenerateEmbedding generates an embedding for the given text.
func (oe *OnnxEmbeddings) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("text is empty")
	}

	tok := oe.tokenize(text)
	return oe.getEmbedding(ctx, tok)
}

// BatchGenerateEmbeddings generates embeddings for a batch of texts.
func (oe *OnnxEmbeddings) BatchGenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, 0, len(texts))
	for _, t := range texts {
		emb, err := oe.GenerateEmbedding(ctx, t)
		if err != nil {
			return nil, err
		}
		out = append(out, emb)
	}

	return out, nil
}
func (oe *OnnxEmbeddings) Close() error {
	// Drain and destroy all sessions from pool
	close(oe.sessionPool)
	for session := range oe.sessionPool {
		if err := session.Destroy(); err != nil {
			return fmt.Errorf("failed to destroy session: %v", err)
		}
	}

	if err := ort.DestroyEnvironment(); err != nil {
		return err
	}

	return nil
}

// tokenize converts input text into token IDs, type IDs, and attention masks using the tokenizer.
func (oe *OnnxEmbeddings) tokenize(text string) *models.TokenizerOutput {
	encoding, err := oe.tokenizer.Encode(tokenizer.NewSingleEncodeInput(tokenizer.NewInputSequence(text)), true)
	if err != nil {
		// In case of error, return empty tokenizer output
		return &models.TokenizerOutput{
			InputIDs:      []uint32{},
			TokenTypeIDs:  []uint32{},
			AttentionMask: []uint32{},
		}
	}

	// Convert []int to []uint32
	ids := make([]uint32, len(encoding.Ids))
	for i, v := range encoding.Ids {
		ids[i] = uint32(v)
	}

	typeIds := make([]uint32, len(encoding.TypeIds))
	for i, v := range encoding.TypeIds {
		typeIds[i] = uint32(v)
	}

	attentionMask := make([]uint32, len(encoding.AttentionMask))
	for i, v := range encoding.AttentionMask {
		attentionMask[i] = uint32(v)
	}

	return &models.TokenizerOutput{
		InputIDs:      ids,
		TokenTypeIDs:  typeIds,
		AttentionMask: attentionMask,
	}
}

// getEmbedding runs the ONNX model to get the embedding for the given tokenized input.
func (oe *OnnxEmbeddings) getEmbedding(ctx context.Context, tok *models.TokenizerOutput) ([]float32, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case session := <-oe.sessionPool:
		defer func() { oe.sessionPool <- session }()
		seqLen := len(tok.InputIDs)
		if seqLen == 0 {
			return nil, fmt.Errorf("no tokens")
		}

		const hiddenSize = int64(384)

		outputTensor, err := ort.NewEmptyTensor[float32](ort.NewShape(1, int64(seqLen), hiddenSize))
		if err != nil {
			return nil, fmt.Errorf("failed to allocate output tensor: %v", err)
		}
		defer outputTensor.Destroy()

		ids, err := makeTensor(tok.InputIDs)
		if err != nil {
			return nil, err
		}
		defer ids.Destroy()

		types, err := makeTensor(tok.TokenTypeIDs)
		if err != nil {
			return nil, err
		}
		defer types.Destroy()

		mask, err := makeTensor(tok.AttentionMask)
		if err != nil {
			return nil, err
		}
		defer mask.Destroy()

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		if err := session.Run([]ort.Value{ids, types, mask}, []ort.Value{outputTensor}); err != nil {
			return nil, fmt.Errorf("failed to run ONNX model: %v", err)
		}

		raw := outputTensor.GetData() // shape [1, seqLen, hidden]
		embed := make([]float32, hiddenSize)

		var used int64

		for i := 0; i < seqLen; i++ {
			if tok.AttentionMask[i] == 0 {
				continue
			}
			used++
			base := i * int(hiddenSize)

			for j := int64(0); j < hiddenSize; j++ {
				embed[j] += raw[base+int(j)]
			}
		}
		if used == 0 {
			return nil, fmt.Errorf("no valid tokens after masking")
		}

		scale := 1.0 / float32(used)
		for j := range embed {
			embed[j] *= scale
		}

		return embed, nil
	}
}

// makeTensor creates an ONNX tensor from a slice of uint32 values.
func makeTensor(x []uint32) (*ort.Tensor[int64], error) {
	inputShape := ort.NewShape(1, int64(len(x)))
	inputData := make([]int64, len(x))
	for i, v := range x {
		inputData[i] = int64(v)
	}
	return ort.NewTensor(inputShape, inputData)
}
