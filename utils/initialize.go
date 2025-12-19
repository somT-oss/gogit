package utils

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/bigkevmcd/go-configparser"
)

type GitRepository struct {
	worktree string
	gitdir   string
}

func repo_file(repo *GitRepository, mkdir bool, path ...string) (string, error) {
	/*
		Generates the full path of the arguement passed to be created
	*/
	file_paths := path[:len(path)-1]
	_, error := repo_dir(repo, mkdir, file_paths...)

	if error != nil {
		log.Fatalf("The error %v occurred", error)
	}
	return repo_path(repo, path...)
}

func initRepo(repo *GitRepository, path string, force bool) (*GitRepository, error) {
	/*
		Initializes the GitRepository object and performs the necessary validation checks before returning a pointer to the git repo object
	*/
	gitdir := filepath.Join(path, ".git")
	newGitdir, _ := filepath.Abs(gitdir)

	repo.worktree = path
	repo.gitdir = newGitdir

	gitdirFileInfo, _ := os.Stat(repo.gitdir)

	if !(force || gitdirFileInfo.IsDir()) {
		log.Fatalf("Not a Git directory %s ", gitdir)
		return repo, errors.New("An unexpected error occurred")
	}

	configFile, err := repo_file(repo, true, "config")
	if err != nil {
		log.Fatalf("The error %s occurred", err)
	}

	if _, err := os.Stat(configFile); err != nil {
		if os.IsNotExist(err) && (force) {
			log.Printf("Skipping validation check for config file")
		} else if !(force) {
			log.Fatalf("This file path does not exist")
		} else {
			log.Fatalf("Unexpected error %v occurred", err)
		}
	}

	if !(force) {
		parser, err := configparser.NewConfigParserFromFile(configFile)
		if err != nil {
			fmt.Println("An error occurred")
		}
		version_number, err := parser.Get("core", "repositoryformatversion")
		if err != nil {
			fmt.Println("An error occurred")
		}
		if int_version_num, err := strconv.Atoi(version_number); err != nil {
			log.Fatalf("The error %s occurred", err)
		} else if int_version_num != 0 {
			log.Fatalf("Unsupported repositoryformatversion: %v", int_version_num)
		}
	}

	return repo, nil
}

func repo_path(repo *GitRepository, path ...string) (string, error) {
	/*
		Returns the full path of the arguement passed to be created
	*/
	return filepath.Join(append([]string{repo.gitdir}, path...)...), nil
}

func repo_dir(repo *GitRepository, mkdir bool, path ...string) (string, error) {
	/*
		Creates the directories of the full paths generated
	*/
	full_path, error := repo_path(repo, path...)
	if error != nil {
		return "", error
	}
	/*
		Checks if the current path exists and checks if it's a directory.
	*/
	if path_info, error := os.Stat(full_path); !os.IsNotExist(error) {
		if path_info.IsDir() {
			return full_path, nil
		}
	}

	if mkdir {
		error := os.MkdirAll(full_path, os.ModePerm)
		if error != nil && !os.IsNotExist(error) {
			return "", error
		}
		return full_path, nil
	} else {
		return "", nil
	}
}

func create_and_write_to_file(repo *GitRepository, info string, file_name string) {
	file_path, err := repo_file(repo, false, file_name)
	if err != nil {
		log.Fatalf("The error %v occurred", err)
	}

	file, err := os.Create(file_path)
	if err != nil {
		log.Fatalf("Could not create the file %s. The error %s occurred", file_path, err)
	}

	defer file.Close()

	_, err = file.WriteString(info)
	if err != nil {
		log.Fatalf("Could not write to the file %s. The error %s occurred", file_path, err)
	}
}

func repo_default_config(repo *GitRepository, path string) {
	file_path, err := repo_file(repo, false, path)

	if err != nil {
		log.Fatalf("The error %s occurred", err)
	}

	ret := configparser.New()

	ret.AddSection("core")
	ret.Set("core", "repositoryformatversion", "0")
	ret.Set("core", "filemode", "false")
	ret.Set("core", "bare", "false")

	error := ret.SaveWithDelimiter(file_path, "=")

	if error != nil {
		log.Fatalf("The error %v occurred", err)
	}
}

func repo_create(path string) GitRepository {
	temp := GitRepository{
		worktree: path,
	}

	repo, err := initRepo(&temp, path, true)

	if err != nil {
		log.Fatalf("The error %v occurred", err)
	}
	// Check to see if the path exists and is a valid directory
	repoWorkTreeInfo, err := os.Stat(repo.worktree)
	if err == nil {
		if !repoWorkTreeInfo.IsDir() {
			log.Fatalf("The path %s is not a directory", repo.worktree)
		}

		// Check to see if the gitdir path exists and is empty
		_, err := os.Stat(repo.gitdir)
		if err == nil {
			dirContent, err := os.ReadDir(repo.gitdir)
			if err != nil {
				log.Fatalf("The error %v occurred!", err)
			}
			if len(dirContent) > 0 {
				log.Fatalf("%v is not empty!", repo.gitdir)
			}
		}
	} else {
		// Create it worktree dir if it doesn't exist
		os.MkdirAll(repo.worktree, os.ModePerm)
	}

	repo_dir(repo, true, "branches")
	repo_dir(repo, true, "objects")
	repo_dir(repo, true, "refs", "tags")
	repo_dir(repo, true, "refs", "heads")

	create_and_write_to_file(repo, "Unnamed repository; edit this file 'description' to name the repository.\n", "description")
	create_and_write_to_file(repo, "ref: refs/heads/master\n", "HEAD")
	repo_default_config(repo, "config")

	return *repo
}

func Cmd_init(path string) {
	repo_create(path)
}

func repo_find(path string, required bool) (*GitRepository, error) {
	/*
		Recursively find the git repo filepath
	*/
	filePath, err := filepath.Abs(path)

	if err != nil {
		fmt.Printf("An error occurred")
	}

	gitPath, err := filepath.EvalSymlinks(filePath)
	// fmt.Println(gitPath)

	if err != nil {
		fmt.Printf("An error occurred")
	}

	potentialGitPath := filepath.Join(gitPath, ".git")
	// fmt.Println(potentialGitPath)
	_, err = os.Stat(potentialGitPath)

	if err == nil {
		log.Println("This git dir path exits")
		temp := GitRepository{
			worktree: gitPath,
		}
		repo, err := initRepo(&temp, gitPath, false)
		if err != nil {
			log.Fatalf("The error %v occurred", err)
		}
		return repo, nil
	}

	parent := filepath.Dir(gitPath)

	if parent == path {
		if required {
			// return new error, No git dir
			log.Fatalf("fatal: no git directory (or any of the parent directory): .git")
			return nil, errors.New("fatal: no git directory (or any of the parent directory): .git")
		} else {
			return nil, errors.New("none")
		}
	}
	return repo_find(parent, required)
}
