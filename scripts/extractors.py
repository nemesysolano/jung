import re
import os
from io import StringIO

empty_tuple = tuple([])
double_new_line = r"(\n(\s*\n)+)"


def remove_upper_case_titles(content):
    return re.sub(r'^(?=.[A-Z])(?!.[a-z]).+$', '', content, flags=re.MULTILINE)

def merge_broken_paragraphs(content):
    return re.sub(r':\n+',': ',re.sub(r'(\w(( )|,|-)?)\n(\s*\n)+\s*(\w|"|“|\d)',  r"\1\n\5", content))

def remove_string(content, text):
    return content.replace(text, '')

def remove_lone_numbers(content):
    return re.sub(r'\b\d+\b', '', content)

def remove_double_spaces(content):
    return re.sub(r'(( |	)+)', ' ', content)

def find_all_double_newline_positions(content):
    return tuple(match.start() for match in re.finditer(double_new_line, content))

def remove_page_numbers(content):
    return re.sub(r'^[Pp][Aa][Gg][Ee]\s+\d+\s*$', '', content, flags=re.MULTILINE)

def save_to_preprocessed(file_path, content):
    preprocessed_folder = "data/preprocessed"
    os.makedirs(preprocessed_folder, exist_ok=True)
    preprocessed_path = os.path.join(preprocessed_folder, os.path.basename(file_path))

    with open(preprocessed_path, 'w', encoding='utf-8') as out_file:
        out_file.write(content)


def find_all_double_newline_position_pairs(content):
    positions = find_all_double_newline_positions(content)
    position_pairs = tuple((positions[i], positions[i + 1]) for i in range(len(positions) - 1))
    return position_pairs

def pipeline(functions, content):
    for function in functions:
        content = function(content)
    return content

def carl_jung_complete_works(file_path):
    buffer = StringIO()
    with open(file_path, 'r', encoding='utf-8') as file:
        content =  re.sub(r'\n\n', r'\n', file.read())
        positions = tuple(match.start() + 3 for match in re.finditer(r'\[P\]', content))
        
        save_to_preprocessed(file_path, content)
        position_pairs = tuple((positions[i], positions[i + 1]-3) for i in range(len(positions) - 1))
        return content, position_pairs

def inner_work_robert_a_johnson(file_path):
    with open(file_path, 'r', encoding='utf-8') as file:
        content = pipeline(
            (
                remove_upper_case_titles,
                lambda content: remove_string(content, "OceanofPDF.com"),
                merge_broken_paragraphs,
            ),
            file.read()
        )

        save_to_preprocessed(file_path, content)
        position_pairs = find_all_double_newline_position_pairs(content)
        return content, position_pairs

def jungs_map_of_the_soul_an_introduction(file_path):
    with open(file_path, 'r', encoding='utf-8') as file:
        content = pipeline(
            (
                remove_lone_numbers,
                lambda text: re.sub(r'(^Step \w+:.*$)', '\1', text),
                merge_broken_paragraphs
            ),
            file.read()
        )

        save_to_preprocessed(file_path, content)
        position_pairs = find_all_double_newline_position_pairs(content)
        return content, position_pairs

def post_jungian_criticism_theory_and_practice(file_path):
    with open(file_path, 'r', encoding='utf-8') as file:
        content = pipeline(
            (
                remove_upper_case_titles,
                merge_broken_paragraphs,
            ),
            file.read()
        )

        save_to_preprocessed(file_path, content)
        position_pairs = find_all_double_newline_position_pairs(content)
        return content, position_pairs

def sacred_knowledge_psychedelics_and_religious(file_path):
    with open(file_path, 'r', encoding='utf-8') as file:
        content = pipeline(
            (
                remove_upper_case_titles,
                merge_broken_paragraphs,
            ),
            file.read()
        )

        save_to_preprocessed(file_path, content)
        position_pairs = find_all_double_newline_position_pairs(content)
        return content, position_pairs

def the_archetypal_imagination(file_path):
    return empty_tuple

def the_dream_of_the_cosmos_a_quest_for_the_soul(file_path):
    with open(file_path, 'r', encoding='utf-8') as file:
        content = pipeline(
            (
                remove_upper_case_titles,
                merge_broken_paragraphs,
                remove_double_spaces
            ),
            file.read()
        )

        save_to_preprocessed(file_path, content)
        position_pairs = find_all_double_newline_position_pairs(content)
        return content, position_pairs

def the_eden_project(file_path):
    with open(file_path, 'r', encoding='utf-8') as file:
        content = pipeline(
            (                
                remove_page_numbers,
                remove_upper_case_titles,
                merge_broken_paragraphs,                
                remove_double_spaces                
            ),
            file.read()
        )

        save_to_preprocessed(file_path, content)
        position_pairs = find_all_double_newline_position_pairs(content)
        return content, position_pairs

def working_with_religious_and_spiritual_issues(file_path):
    with open(file_path, 'r', encoding='utf-8') as file:
        content = pipeline(
            (                
                remove_page_numbers,
                remove_upper_case_titles,
                merge_broken_paragraphs,                
                remove_double_spaces                
            ),
            file.read()
        )

        save_to_preprocessed(file_path, content)
        position_pairs = find_all_double_newline_position_pairs(content)
        return content, position_pairs

def homer_mb(file_path):
    book_start_indicator = r'^\s*BOOK\s+\S+\s*$'
    with open(file_path, 'r', encoding='utf-8') as file:
        content = file.read()

        save_to_preprocessed(file_path, content)
        position_pairs = find_all_double_newline_position_pairs(content)
        filtered_position_pairs = []

        for position in position_pairs:
            chunk = content[position[0]:position[1]]
            if not re.search(book_start_indicator, chunk):
                filtered_position_pairs.append(position)
        return content, tuple(filtered_position_pairs)
