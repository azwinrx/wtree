# wtree

A small terminal app that creates and removes git worktrees by issue number.

A git worktree is an extra working folder for the same repository. Each folder uses a different branch, so you can work on several tasks without switching branches.

The messages that `wtree` prints are in Indonesian.

## Requirements

- Go 1.27 or newer
- Git
- A remote named `origin`

`wtree` is built and tested on Windows.

## Install

Run this from the folder of this repository:

```powershell
go install .
```

The program is installed in `%USERPROFILE%\go\bin`. That folder must be in your PATH. Run the command again each time the code changes.

## Usage

`wtree` works on the repository where you run it. You can also run it from a subfolder or from another worktree of the same repository.

### Create a worktree

The branch must already exist on GitHub.

```powershell
wtree create 62 63
```

The branch `feat/62-login` gets a folder named `feat-62-login` next to the main folder:

```
projects\
  app\              main folder
  feat-62-login\    new worktree
```

A worktree that already exists is skipped. If one number fails, the numbers after it are still processed.

### Remove a worktree

```powershell
wtree clean 62
```

The program shows what it will remove and then asks for confirmation. Only the answer `y` removes anything.

| Condition | Action |
|---|---|
| There are uncommitted changes | Refused |
| There are commits that are not pushed | Refused |
| The branch has no upstream on `origin` | Refused |
| The terminal is inside that worktree | Refused |
| There are untracked files | Listed, deleted after `y` |
| There are junctions (Windows folder links) | Listed, the link is removed after `y`, the files in the real folder are kept |

Branches and Docker containers are never touched.

> **Warning:** files that git ignores, such as `.env` and `vendor`, are deleted too, and they are not listed one by one. Copy them first if you still need them.

## How a number matches a branch

The issue number is the first number in the branch name, and it must match exactly.

| Branch | `62` | `13` |
|---|---|---|
| `feat/62-support-tls-13` | match | no match |
| `feat/162-login` | no match | no match |

If more than one branch matches, the program lists them and does not choose one for you.

## Troubleshooting

**`branch tidak ditemukan di GitHub`** (branch not found on GitHub)

The branch was not created yet, or it was deleted on GitHub, for example after a merge. If you still have the local branch and want to open it again, use git directly:

```powershell
git worktree add ..\feat-62-login feat/62-login
```

**The worktree is behind GitHub**

`create` uses the local branch if there is one, and does not update it. Run `git pull` inside that worktree.

**`clean` fails with `Permission denied`**

A terminal or an editor is using the folder. Close it, then check `git worktree list`. If the worktree is no longer listed, delete the leftover folder yourself.

## Limitations

- `create` does not add junctions yet. Folders that are shared through junctions must be linked by hand.
- `clean` uses local git records to check for commits that are not pushed. It does not contact GitHub for this step.

## Development

```powershell
go test ./...
go vet ./...
golangci-lint run ./...
```

The tests use temporary git repositories, so they never touch your real ones.

Each package has one job:

```
main.go              reads the command and checks the numbers
internal\
  create\            the create command
  clean\             the clean command
    clean.go         main flow
    untracked.go     finds untracked files
    plan.go          shows what will be removed
    remove.go        removes it
  safety\            refuses when code is not safe on GitHub yet
  junction\          finds junctions
  issue\             matches issue numbers to branches
  git\               runs git and reads its output
  prompt\            asks y/N questions
  folder\            compares folder paths
  testrepo\          makes temporary repositories, only for tests
```

`create` and `clean` use the other packages, never the other way around. They do not use each other either, except that the `clean` tests need a worktree made by `create`.
