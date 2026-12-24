# Learning Hub

Hands-on courses you learn by doing. Each course is a series of short labs. You edit a file, run a checker against real software on your own machine, and the checker tells you whether you passed.

## Courses

| Course | What you learn | Labs | Time |
|---|---|---|---|
| [HAProxy: from one endpoint to a safe rollout](haproxy/README.md) | Routing, load balancing, health checks, blue/green switching, metrics, draining, TLS, reloads and automated rollouts | 10 (00–09) | About 2–2.5 hours |
| [gRPC fundamentals: Go server, Python client](grpc/README.md) | Protobuf contracts, unary and streaming RPCs, status codes, deadlines and cancellation | 6 (00–05) | About 1.5 hours |
| [OAuth in Go](oauth/README.md) | Authorization codes, PKCE, scopes, token rotation, revocation, client credentials and optional OIDC | 11 (00–10) | Self-paced |

## Quick start (HAProxy)

Natively, with Python 3.10+, HAProxy 3.0+ and OpenSSL 3.x installed:

```sh
cd haproxy/labs/00-setup
python3 check.py
```

Or in Docker, with nothing installed but Docker Compose:

```sh
cd haproxy
docker compose build
docker compose run --rm lab                                  # Lab 00
docker compose run --rm lab python3 01-routing/check.py      # any other lab
```

The container mounts the course folder read-only. Edit files on your host and rerun the command; you only need to rebuild when the image changes. See [Lab 00](haproxy/labs/00-setup/README.md) for install commands for macOS and Debian.

## Quick start (gRPC)

With Go 1.23+, Python 3.10–3.14 with venv, and GNU Make installed:

```sh
cd grpc
make setup
cd labs/00-setup
python3 check.py
```

On Debian and Ubuntu, install `python3.12-venv` first. See [Lab 00](grpc/labs/00-setup/README.md).

## Quick start (OAuth)

With Go 1.24+ and Python 3.9+ installed, start from the repository root.

```sh
cd oauth
python3 labs/00-setup/check.py
```

[Lab 00](oauth/labs/00-setup/README.md) builds three Go services and checks their HTTP baseline. Then start [Lab 01](oauth/labs/01-fundamentals/README.md). Docker and PostgreSQL are optional for the isolated exercises.

## Usage

You learn with three tools, and each has its own job:

| Part | Role | What it keeps |
|---|---|---|
| **Chat**: the tutor | Explains each concept, interviews you after the lab, grades your answers and writes new labs | Nothing. Each session starts from scratch |
| **Git**: the record | Links what you understood (notes and interview results) to what you built (your edited files) | Your full history: one commit per lab you pass |
| **This repo**: the project | Grows one lab at a time. Each lab builds on the earlier ones, and new courses are added next to the existing ones | Course material: starter files, checkers and solutions |

The chat forgets everything when a session ends, but git keeps it. Commit anything from a session that you want to keep. The next session reads that history to pick up where you stopped.

### Branches

| Branch | Holds | Written by |
|---|---|---|
| `main` | Course material only. Its starter files must still fail their checks | Course authors |
| `learn/<course>` | Your work on one course: edited starter files and notes | You |
| `course/<slug>` | A new course or a new set of labs being drafted | The tutor, reviewed by you |

Never commit your own solutions to `main`. Keep it clean so every new run starts from failing starter files.

Start a course:

```sh
git switch -c learn/haproxy main
```

Get course updates such as new labs or fixes:

```sh
git fetch origin
git switch learn/haproxy
git merge origin/main
```

A merge conflict means the course changed a starter file you also edited. Keep your version, unless the commit on `main` says it fixed a bug in that starter file. In that case, take theirs and redo your edit.

### The lab loop

Work on your `learn/<course>` branch and repeat these steps for each lab:

1. **Brief.** Start a chat with the [session prompt](#session-prompt). The tutor explains the lab's concept in a few sentences and names its source, the letter listed in `SOURCES.md`. It does not solve the lab for you.
2. **Hands-on.** Read the lab's `README.md` and `COMPONENTS.md` (which files to edit), then run `python3 check.py`. The starter fails on purpose. Edit the file the README names, then rerun the check until it passes.
3. **Show your work.** Give the tutor your `git diff` and the check output. A tutor that can run commands runs the check on your folder itself and doesn't take "it passed" on trust.
4. **Interview.** The tutor asks the lab's *Mastery check* questions one at a time and grades each answer against the course's answer key in `labs/solutions/` (`NN-topic/ANSWERS.md` or the shared `ANSWERS.md`). When you miss one, it explains what you got wrong and asks the *Retry* question or a new variant. You go to the next lab only after you pass.
5. **Record.** Write `labs/NN-topic/NOTES.md` covering what you missed, the right answer in your own words, and any command worth remembering. Then commit the lab:

   ```sh
   git add haproxy/labs/05-observe
   git commit -m "haproxy 05-observe: pass" \
              -m "Interview: Q1 pass, Q2 pass. Missed scur vs stot; retry passed."
   ```

Make one commit per lab. The subject line says which lab you passed. The body records how the interview went.

### Session prompt

Paste this at the start of each chat session and fill in the `<...>` parts:

```text
You are my tutor for the <course> course in my learning-hub repo.
I am on lab <NN-topic>. Labs I have passed so far:
<output of: git log --oneline main..HEAD>

Rules:
- Explain the concept briefly and cite its source letter from SOURCES.md.
  Do not write the solution for me.
- When I say I'm done, verify my diff and the check.py output first.
- Then interview me: ask the lab's mastery questions one at a time.
  Grade each answer against the answer key, and never show me the key
  before I answer.
- If I answer wrong, explain the gap, then ask the retry question or a
  new variant. Don't move on until I pass.
- Finish with a 3-line summary for NOTES.md and a commit message body.
```

**Best:** run [Claude Code](https://claude.com/claude-code) in this repo. It can read `git log`, run the checker and open the answer key without showing it to you. The `t-labs` skill tutors in this format.

**In a web chat** that can't see the repo, paste the lab's `README.md`, your diff and the check output. The tutor grades from its own knowledge and `SOURCES.md`, so open `ANSWERS.md` yourself afterwards to confirm.

### Track and review

```sh
git log --oneline main..learn/haproxy           # labs you have passed
git log --format='%s%n%b' main..learn/haproxy   # interview result for each lab
git diff main..learn/haproxy -- haproxy/labs/05-observe   # what you changed from the starter
git diff --no-index haproxy/labs/05-observe/observe.py \
                    haproxy/labs/solutions/05-observe/observe.py   # your code against the reference
git restore --source=main haproxy/labs/05-observe     # reset a lab to its starter and redo it
git tag haproxy-done learn/haproxy              # after the last lab
```

To review a course later, open a new chat, paste your `NOTES.md` files and ask the tutor to quiz you on the questions you missed before. Each note is a record of something you once got wrong.

### Grow the repo

Courses get bigger the same way you learn them: one lab at a time, and every lab is checked before it lands on `main`.

1. Branch off: `git switch -c course/<slug> main`.
2. In the chat, run `/t-labs <topic>` (or ask "make labs for <topic>") and have it write to `<slug>/` at the repo root. To extend an existing course, number the new labs after the last one (`10-...`). A new lab may use only what the earlier labs taught.
3. Before you merge, the tutor runs the checker three times against each lab. The reference solution must pass. The starter must fail. A plausible wrong answer must also fail. It records the output in `labs/solutions/NN-topic/verification.log`.
4. Review the work, add a row to the [Courses](#courses) table, and merge into `main`.
5. Merge `main` into your `learn/<course>` branch and carry on with the lab loop.

## Course layout

Each course is a top-level folder with this layout:

```
<course>/
├── README.md          Course map: prerequisites, lab list, pass criteria
├── SOURCES.md         Official references each lab is based on
├── Dockerfile         Optional container with the tools already installed
├── compose.yaml
└── labs/
    ├── 00-setup/      Check your environment first
    ├── NN-topic/
    │   ├── README.md  The task and the mastery-check questions
    │   ├── COMPONENTS.md  What each file is, and which ones you edit
    │   ├── check.py   Run this to test your work
    │   ├── NOTES.md   Your notes (only on your learn/ branch)
    │   └── ...        The starter file you edit
    ├── _shared/       Helpers the checkers use
    └── solutions/     Answer keys, worked solutions and test logs
```

Each lab stands alone, so you can start any lab without completing the earlier ones. Only look in `labs/solutions/` after you finish a lab.

## Safety

The checkers start temporary services and real HAProxy processes on loopback, and remove them when they finish. Some labs briefly open local admin ports or create throwaway certificates. Run the labs on a private development machine or in the provided container.

The gRPC checkers build and start a plaintext Go server on a random loopback port and stop it when they finish. `make setup` needs internet once, to install the pinned Python packages, Go generators and modules.

Use synthetic data for the OAuth labs. Keep local database credentials in `oauth/.env` and out of Git. The [service assignments](oauth/INTEGRATION.md) start with a health-check scaffold.

_Updated: 2026-12-25_
