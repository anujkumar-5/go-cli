# TaskCtl - Task Management CLI

A powerful command-line tool for managing your tasks efficiently.

## Installation

```bash
go build -o taskctl
```

## Usage

### Add a task
```bash
taskctl add "Complete project documentation"
taskctl add "Fix bug in API" --priority high --tags bug,urgent
```

### List tasks
```bash
taskctl list
taskctl list --status pending
taskctl list --sort relevance --limit 10
```

### Update a task
```bash
taskctl update 1 --status completed
taskctl update 2 --priority high --due 2024-12-31
```

### Delete a task
```bash
taskctl delete 1
taskctl delete 2 --force
```

## Features

- Create and manage tasks with priorities and tags
- Filter and sort tasks efficiently  
- Simple file-based storage
- Cross-platform support

## Configuration

TaskCtl stores tasks in `~/.taskctl/tasks.json` by default.

Use `--config` flag to specify a custom configuration file.

## Advanced Usage

Combine filters for powerful queries:
```bash
taskctl list --status pending --priority high --tags urgent
```

Sort results by relevance or date:
```bash
taskctl list --sort relevance
```

---

For more information, run `taskctl --help` for any command.
