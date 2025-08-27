from pdfminer.high_level import extract_text
from pdfminer.high_level import extract_text_to_fp
from files import file_name_from_path, change_file_extension
import sys
import re


def pdf_between_delimiters_impl(file_path, start, end):
    content = extract_text(file_path)
    start_idx = content.find(start)
    end_idx = content.find(end, start_idx + len(start)) if start_idx != -1 else -1
    if start_idx != -1 and end_idx != -1:
        extracted = content[start_idx + len(start):end_idx]
    else:
        extracted = ""
    return save_to_output_path(file_path, remove_form_feeds(extracted))

def text_between_delimiters_impl(file_path, start, end):
    output_path = f"data/extracted/{file_name_from_path(change_file_extension(file_path, 'txt'))}"
    with open(file_path, 'r', encoding='utf-8') as f_in, \
         open(output_path, 'w', encoding='utf-8') as f_out:
        content = f_in.read()
        start_idx = content.find(start)
        end_idx = content.find(end, start_idx + len(start)) if start_idx != -1 else -1

        if start_idx != -1 and end_idx != -1:
            extracted = content[start_idx + len(start):end_idx]
        else:
            extracted = ""
        f_out.write(remove_form_feeds(extracted))
    return output_path

def pdf_between_patterns_impl(file_path, start_pattern, end_pattern):
    content = extract_text(file_path)
    start_pattern_match = re.search(start_pattern, content, re.MULTILINE)
    
    if start_pattern_match is None:
        return ""

    start_idx = start_pattern_match.end()
    subtext = content[start_idx:]
    end_pattern_match = re.search(end_pattern, subtext, re.MULTILINE)

    if end_pattern_match is None:
        return ""

    end_idx = end_pattern_match.start()
    extracted_content = subtext[:end_idx]
    return save_to_output_path(file_path, remove_form_feeds(extracted_content))

def save_to_output_path(file_path, content):
    output_path = f"data/extracted/{file_name_from_path(change_file_extension(file_path, 'txt'))}"
    with open(output_path, 'w', encoding='utf-8') as f:
        f.write(content)
    return output_path

def remove_form_feeds(content):
    return content.replace('\f', '\n')

def pdf_between_delimiters(start, end):
    return lambda file_path: pdf_between_delimiters_impl(file_path, start, end) 

def pdf_between_patterns(start, end):
    return lambda file_path: pdf_between_patterns_impl(file_path, start, end)

def text_between_delimiters(start, end):
    return lambda file_path: text_between_delimiters_impl(file_path, start, end)

def text(file_path):
    output_path = f"data/extracted/{file_name_from_path(change_file_extension(file_path, 'txt'))}"
    with open(file_path, 'r', encoding='utf-8') as f_in, \
         open(output_path, 'w', encoding='utf-8') as f_out:
        content = f_in.read()
        f_out.write(remove_form_feeds(content))
    return output_path

def pdf(file_path):
    content = remove_form_feeds(extract_text(file_path))
    return save_to_output_path(file_path, content)
