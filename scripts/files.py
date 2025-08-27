
import os
import sys

def change_file_extension(file_name, extension):
    base_name, _ = os.path.splitext(file_name)
    return f"{base_name}.{extension}"

def file_name_from_path(file_path):
    return os.path.basename(file_path)