#!/usr/bin/env python3
import sys
import os

ROOT_PATH = os.getcwd()
CODE_DATA = 'package main\n\nimport (\n	"cory/Utils"\n	"fmt"\n	"regexp"\n	"strconv"\n	"strings"\n)\n\nfunc main() {\n\n}\n\nfunc PartOne(input string) int {\n	return 0\n}'


def CreateFolders(folders):
  created = []
  for folder in folders:
    if not os.path.exists(folder):
      print(f"new folder '{folder}'")
      os.makedirs(folder)
      created.append(folder)
  return created


def CreateFiles(files):
    for file in files:
      if not os.path.exists(file):
        print(f"new file '{file}'")
        # write out code file
        if file.endswith(".go"):
          f = open(file, 'a')
          f.write(CODE_DATA)
        if file.endswith(".txt"):
          f = open(file, 'a')
          f.write("")


def main():
  print("___ advent next day setup script ___")

  day_num = input("Day number?: (int) ")
  base_path = ROOT_PATH + f"/Day{day_num}"

  input_folder = [f"{base_path}/inputs", f"{base_path}"]

  created = CreateFolders(input_folder)
  
  files = [f"{base_path}/inputs/puzzle_data.txt", f"{base_path}/day_{day_num}.go", f"{base_path}/inputs/sample_data.txt"]
  
  CreateFiles(files)


if __name__ == '__main__': main()
