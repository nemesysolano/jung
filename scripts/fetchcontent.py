import extractors
import loaders
import spacy
import os
import json
from multiprocessing import Pool
from lemmatizer import lemmatize_chunk

language_model = spacy.load("en_core_web_sm")
end_of_line = r"\n+"
excluded_lemmas = set(["PUNCT", "SPACE"])
possesive = r"(’|`|')(s|t)"
number = r"\d+(\.\d+)?"

call_backs = {
    # "Inner_Work-Robert_A_Johnson.pdf": (loaders.pdf_between_delimiters("\fWaking Up to the Unconscious", "\fBibliography"), extractors.inner_work_robert_a_johnson),
    # "The-Collected-Works-Jung.txt": (loaders.text, extractors.carl_jung_complete_works),
    # "Jungs-Map-of-the-Soul-An-introduction.pdf": (loaders.pdf_between_delimiters("\fIntroduction", "\fNotes"), extractors.jungs_map_of_the_soul_an_introduction),
    # "Sacred-knowledge-psychedelics-and-religious.pdf": (loaders.pdf_between_delimiters("I NTRODUCTION", "Epilogue") , extractors.sacred_knowledge_psychedelics_and_religious),
    # "The-dream-of-the-cosmos-a-quest-for-the-soul.pdf": (loaders.pdf_between_patterns("^William	Anderson$", "Bibliography"), extractors.the_dream_of_the_cosmos_a_quest_for_the_soul),
    # "The-eden-project-in-search-of-the-magical-other-2-pdf-free.pdf": (loaders.pdf_between_patterns("^Preface$", "^Glossary of Jungian Terms$"), extractors.the_eden_project),
    # "Working_with_Religious_and_Spiritual_Iss.pdf": (loaders.pdf, extractors.working_with_religious_and_spiritual_issues),
    "iliad.mb.txt": (loaders.text, extractors.homer_mb),
    "odyssey.mb.txt": (loaders.text, extractors.homer_mb),
}


def lemmatize(extractor, output_path):
    output_file = os.path.join("data","lemmatized", os.path.splitext(os.path.basename(output_path))[0] + ".json")
    content, position_pairs = extractor(output_path)
    lemmatized_chunks = list(map(lambda position: lemmatize_chunk(position, content), position_pairs))
    os.makedirs("data/lemmatized", exist_ok=True)    
    with open(output_file, "w", encoding="utf-8") as f:
        json.dump({'chunks': lemmatized_chunks}, f, ensure_ascii=False, indent=2)
    return output_file


def process_file(file_name):
    file_path = f"data/collected-works/{file_name}"
    loader, extractor = call_backs[file_name]
    output_path = loader(file_path)
    return lemmatize(extractor, output_path)

if __name__ == '__main__':
    pool = Pool(processes=4)
    pool.map(process_file, call_backs.keys())
    pool.close()
    pool.join()
    