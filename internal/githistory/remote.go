package githistory

import (
	"context"
	"fmt"
	"netconfig/internal/config"

	"github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	gitssh "github.com/go-git/go-git/v5/plumbing/transport/ssh"
)

func remoteAuth(cfg config.RemoteStorage, secret []byte) (transport.AuthMethod, error) {
	switch cfg.Auth {
	case "http":
		return &githttp.BasicAuth{Username: cfg.Username, Password: string(secret)}, nil
	case "ssh_password":
		return &gitssh.Password{User: cfg.Username, Password: string(secret)}, nil
	case "ssh_key":
		keys, err := gitssh.NewPublicKeys(cfg.Username, secret, "")
		if err != nil {
			return nil, fmt.Errorf("parse SSH private key: %w", err)
		}
		return keys, nil
	default:
		return nil, fmt.Errorf("unsupported remote authentication")
	}
}

func Check(ctx context.Context, cfg config.RemoteStorage, secret []byte) error {
	auth, err := remoteAuth(cfg, secret)
	if err != nil {
		return err
	}
	remote := git.NewRemote(nil, &gitconfig.RemoteConfig{Name: "origin", URLs: []string{cfg.URL}})
	_, err = remote.ListContext(ctx, &git.ListOptions{Auth: auth, InsecureSkipTLS: cfg.InsecureSkipTLS})
	if err == transport.ErrEmptyRemoteRepository {
		return nil
	}
	return err
}

func Push(ctx context.Context, root string, cfg config.RemoteStorage, secret []byte) error {
	repo, err := git.PlainOpen(root)
	if err != nil {
		return err
	}
	auth, err := remoteAuth(cfg, secret)
	if err != nil {
		return err
	}
	if _, err := repo.Remote("origin"); err == git.ErrRemoteNotFound {
		if _, err := repo.CreateRemote(&gitconfig.RemoteConfig{Name: "origin", URLs: []string{cfg.URL}}); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	head, err := repo.Head()
	if err != nil {
		return err
	}
	branch := plumbing.ReferenceName("refs/heads/" + cfg.Branch)
	options := &git.PushOptions{RemoteName: "origin", RemoteURL: cfg.URL, RefSpecs: []gitconfig.RefSpec{gitconfig.RefSpec(head.Hash().String() + ":" + branch.String())}, Auth: auth, InsecureSkipTLS: cfg.InsecureSkipTLS}
	if err := repo.PushContext(ctx, options); err != nil && err != git.NoErrAlreadyUpToDate {
		return err
	}
	return nil
}
