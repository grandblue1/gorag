from optimum.onnxruntime import ORTModelForFeatureExtraction
from transformers import AutoTokenizer

model_checkpoint = "sentence-transformers/all-MiniLM-L6-v2"
save_directory = "./onnx"

ort_model = ORTModelForFeatureExtraction.from_pretrained(
    model_checkpoint,
    export=True
)
tokenizer = AutoTokenizer.from_pretrained(model_checkpoint)

ort_model.save_pretrained(save_directory)
tokenizer.save_pretrained(save_directory)