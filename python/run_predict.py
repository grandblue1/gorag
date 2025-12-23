import torch
from transformers import AutoTokenizer, AutoModel

model_name = "sentence-transformers/all-MiniLM-L6-v2"

tokenizer = AutoTokenizer.from_pretrained(model_name)
model = AutoModel.from_pretrained(model_name)

input_text = ["Hello, how are you?", "Fuck you little bastard."]
inputs = tokenizer(
    input_text,
    return_tensors="pt",
    padding=True,
    truncation=True,
    add_special_tokens=True
)

with torch.no_grad():
    outputs = model(**inputs)
    token_embeds = outputs.last_hidden_state
    attention = inputs["attention_mask"]
    embeddings = (token_embeds * attention.unsqueeze(-1)).sum(dim=1) / attention.sum(dim=1, keepdim=True)


print("Token-level outputs shape:", outputs.last_hidden_state.shape)
print("Sentence embeddings shape:", embeddings.shape)
print(embeddings)