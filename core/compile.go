package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/mitchellh/mapstructure"
	"github.com/vanilla-os/vib/api"
)

// Compile and build the recipe using the specified runtime
func CompileRecipe(recipePath string, arch string, runtime string, isRoot bool, origGid int, origUid int, containerfilePath string, storagePath string) error {
	recipe, err := BuildRecipe(recipePath, arch, containerfilePath)
	if err != nil {
		return err
	}

	syscall.Setegid(0)
	syscall.Seteuid(0)
	switch runtime {
	case "docker":
		err = compileDocker(recipe, origGid, origUid, storagePath)
		if err != nil {
			return err
		}
	case "podman":
		err = compilePodman(recipe, origGid, origUid, storagePath)
		if err != nil {
			return err
		}
	case "buildah":
		return fmt.Errorf("buildah not implemented yet")
	default:
		return fmt.Errorf("no runtime specified and the prometheus library is not implemented yet")
	}
	syscall.Setegid(origGid)
	syscall.Seteuid(origUid)

	for _, finalizeInterface := range recipe.Finalize {
		var module Finalize

		err := mapstructure.Decode(finalizeInterface, &module)
		if err != nil {
			return err
		}
		err = LoadFinalizePlugin(module.Type, finalizeInterface, &recipe, arch, runtime, isRoot, origGid, origUid)
		if err != nil {
			return err
		}
	}

	fmt.Printf("Image %s built successfully using %s\n", recipe.Id, runtime)

	return nil
}

// Build an OCI image using the specified recipe through Docker
func compileDocker(recipe api.Recipe, gid int, uid int, storage string) error {
	docker, err := exec.LookPath("docker")
	if err != nil {
		return err
	}

    if storage != "" {
        return fmt.Errorf("custom storage path is not supported by Docker runtime")
    }

	cmd := exec.Command(
		docker, "build",
		"-t", fmt.Sprintf("localhost/%s", recipe.Id),
		"-f", recipe.Containerfile,
		".",
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = recipe.ParentPath

	return cmd.Run()
}

// Build an OCI image using the specified recipe through Podman
func compilePodman(recipe api.Recipe, gid int, uid int, storage string) error {
	podman, err := exec.LookPath("podman")
	if err != nil {
		return err
	}

	var cmd *exec.Cmd

	if storage != "" {
		graphRoot := filepath.Join(storage, "graph")
		runRoot := filepath.Join(storage, "run")

		cmd = exec.Command(
			podman,
			"--root", graphRoot,
			"--runroot", runRoot,
			"build",
			"-t", fmt.Sprintf("localhost/%s", recipe.Id),
			"-f", recipe.Containerfile,
			".",
		)
	} else {
		cmd = exec.Command(
			podman,
			"build",
			"-t", fmt.Sprintf("localhost/%s", recipe.Id),
			"-f", recipe.Containerfile,
			".",
		)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = recipe.ParentPath

	return cmd.Run()
}
