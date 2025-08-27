import spacy
import re
import os
import json

language_model = spacy.load("en_core_web_sm")
end_of_line = r"\n+"
excluded_lemmas = {"PUNCT", "SPACE"}
possessive = r"(’|`|')(s|t)"
number = r"\d+(\.\d+)?"
blank_space_normalized = r'(\S) (\S)'

def lemmatize_to_list(text):
    """Return an ordered list of unique lemmas for the given text (order of first appearance)."""
    # Accept either raw string or already-created Doc
    if not isinstance(text, str):
        # e.g. a spaCy Doc accidentally passed
        text = getattr(text, "text", str(text))
    doc = language_model(text)
    seen = {}
    for token in doc:
        if token.pos_ in excluded_lemmas:
            continue
        if re.search(possessive, token.text):
            continue
        if re.search(number, token.text):
            continue
        lemma = token.lemma_.strip()
        if not lemma:
            continue
        # Preserve first-seen order
        if lemma not in seen:
            seen[lemma] = None
    return sorted(seen.keys())

def lemmatize_to_text(text):
    """Return a text string of lemmas (contract useful for Go side)."""
    lemmas_list = lemmatize_to_list(text)
    lemmatized_chunk = ' '.join(lemmas_list)
    return lemmatized_chunk

def lemmatize_chunk(position, content):
    start, end = position
    
    chunk = re.sub(end_of_line, ' ', content[start:end], flags=re.MULTILINE).strip()
    lemmatized_chunk = lemmatize_to_text(chunk)
    return {'plain': chunk, 'lemmatized': lemmatized_chunk}

def lemmatize(extractor, output_path):
    output_file = os.path.join("data","lemmatized", os.path.splitext(os.path.basename(output_path))[0] + ".json")
    content, position_pairs = extractor(output_path)
    lemmatized_chunks = list(map(lambda position: lemmatize_chunk(position, content), position_pairs))
    os.makedirs("data/lemmatized", exist_ok=True)    
    with open(output_file, "w", encoding="utf-8") as f:
        json.dump({"chunks": lemmatized_chunks}, f, ensure_ascii=True, indent=2)
    return output_file