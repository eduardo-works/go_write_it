# WritΞIt

WritΞIt is a Go command-line tool designed to help writers manage
their creative writing projects, maintain a consistent file structure,
and compile [Markdown](https://www.markdownguide.org) manuscripts
into [LibreOffice](https://www.libreoffice.org) documents.

WritΞIt is not a text editor. It allows writers to use their preferred
editor while taking care of project organization, manuscript versioning,
file naming conventions, and document compilation.

## 📖 Features

- Create and manage creative writing projects.
- Organize manuscripts into chapters, parts, and versions.
- Create, insert, version, and delete manuscripts.
- Append and insert project parts.
- Maintain consistent file naming conventions.
- Maintain a predictable directory structure.
- Normalize and import existing manuscript files.
- Store project and manuscript metadata in a local SQLite database.
- Generate JSON snapshots of project metadata.
- Integrate with Git for project version control.
- Assemble manuscripts into a single Markdown document.
- Compile manuscripts into OpenDocument Text (ODT) files.
- Convert images to JPEG or PNG.
- Provide a built-in manuscript formatting reference.

## 📦 Requirements

- Git — for project version control.
- Pandoc — for document compilation.

LibreOffice or another ODT-compatible application is recommended
for viewing and editing compiled documents.

SQLite is embedded in the application and does not require
a separate database server.

## 🚧 Project types

WritΞIt supports three types of writing projects:

| Type         | Description                                          |
| ------------ | ---------------------------------------------------- |
| `standalone` | A single manuscript, such as a short story or essay. |
| `chaptered`  | A manuscript organized into chapters.                |
| `parted`     | A manuscript organized into parts and chapters.      |

By default, projects use the `standalone` type.

## ⚜️ Getting started

### Create a project

Create a standalone writing project:

```bash
writeit project create ./books "My Short Story"
```

Create a project organized into chapters:

```bash
writeit project create ./books "My First Novel" \
  --author="John Doe" \
  --type=chaptered
```

Create a project divided into multiple parts:

```bash
writeit project create ./books "My First Novel" \
  --author="John Doe" \
  --type=parted \
  --parts=3
```

### Manage project metadata

```bash
writeit project info ./books/my-first-novel
writeit project rename ./books/my-first-novel "My New Title"
writeit project update ./books/my-first-novel --author="Jane Doe"
```

## 📁 Manuscript management

WritΞIt manages manuscript filenames, indexes, and versions,
allowing writers to focus on their manuscripts rather than
their underlying file structure.

### Create a manuscript

```bash
writeit manuscript create ./books/my-first-novel/capitulos "The Beginning"
```

### Create a new version

```bash
writeit manuscript version ./capitulos/i0010_v01_the-beginning.md
```

A new version is created without overwriting the original manuscript.

### Insert a manuscript

```bash
writeit manuscript insert ./capitulos/i0010_v01_the-beginning.md "A New Chapter"
```

WritΞIt adjusts the indexes and filenames of subsequent manuscripts
to accommodate the inserted manuscript.

### Delete a manuscript

```bash
writeit manuscript delete ./capitulos/i0010_v02_the-beginning.md
```

Manuscript deletion is subject to project consistency and Git
working tree checks.

## 🧩 Part management

Projects of type `parted` support additional operations for
managing their internal structure.

### Append a part

```bash
writeit part add ./books/my-first-novel
```

A new part is appended to the project.

### Insert a part

```bash
writeit part insert ./books/my-first-novel/parte_01
```

WritΞIt adjusts the numbering and filenames of subsequent parts
and their manuscripts as required.

Parts can also be inserted using an existing manuscript as
a reference, allowing an existing part to be split.

## 🔄 Manuscript normalization and import

WritΞIt can identify and normalize manuscript files that do not
follow the project's naming conventions.

### Normalize manuscript filenames

```bash
writeit project normalize ./books/my-first-novel
```

Files that cannot be normalized are reported for manual review.

### Import normalized manuscripts

```bash
writeit project import-normalized ./books/my-first-novel
```

Normalized manuscripts are imported into the project's local
database.

## 📝 Manuscript assembly and compilation

WritΞIt can assemble a writing project into a single Markdown
document and compile it into an OpenDocument Text (ODT) file.

Only the latest version of each manuscript is included in
the assembled document.

### Assemble a project

```bash
writeit master assemble ./books/my-first-novel
```

This operation generates the project's `master.md` file,
including manuscript statistics and author information.

### Compile the master document

```bash
writeit master compile ./books/my-first-novel
```

The assembled Markdown document is converted into an ODT file
using Pandoc and a built-in document template.

### Assemble and compile

```bash
writeit master build ./books/my-first-novel
```

This command performs both operations in a single step.

Compiled documents are stored in the project's `meta` directory.

## 🖼️ Image conversion

WritΞIt can convert images into a format suitable for use
in writing projects.

```bash
writeit image convert ./books/my-first-novel ./cover.webp
```

The output format is selected automatically:

- PNG for images containing transparency.
- JPEG for opaque images.

The converted image retains its original base filename and
is stored in the project's `meta` directory.

## 📐 Formatting reference

WritΞIt supports additional Markdown formatting conventions
for creative writing, including:

- Author information.
- Part names.
- Epigraphs and epigraph authors.
- Scene dividers.
- Poetry.
- End-of-manuscript markers.

Display the built-in formatting reference:

```bash
writeit reference
```

These formatting conventions are supported by the built-in
document templates used during compilation.

## 💾 Project metadata and snapshots

Each project maintains its own local SQLite database containing
project metadata, manuscript information, indexes, and versions.

WritΞIt also generates JSON snapshots of project metadata,
providing a human-readable representation of the project's
registered structure.

The database remains the authoritative source of project metadata.

All project data is stored locally. No external database server,
cloud service, or internet connection is required for normal
project management.

## 🔀 Git integration

WritΞIt integrates with Git to support project version control
and protect the consistency of manuscript operations.

Project creation includes Git staging and an initial project
commit within the existing repository.

Operations that modify the project structure may require a
clean Git working tree.

Writers remain responsible for managing their Git repositories
and committing their writing changes.

## 🛠️ Available commands

### Project management

| Command                     | Description                     |
| --------------------------- | ------------------------------- |
| `project create`            | Create a new writing project.   |
| `project info`              | Display project information.    |
| `project rename`            | Rename a project.               |
| `project update`            | Update project metadata.        |
| `project normalize`         | Normalize manuscript filenames. |
| `project import-normalized` | Import normalized manuscripts.  |

### Manuscript management

| Command              | Description                      |
| -------------------- | -------------------------------- |
| `manuscript create`  | Create a new manuscript.         |
| `manuscript insert`  | Insert a manuscript.             |
| `manuscript version` | Create a new manuscript version. |
| `manuscript delete`  | Delete a manuscript version.     |

### Part management

| Command               | Description                       |
| --------------------- | --------------------------------- |
| `part add`            | Append a new part to the project. |
| `part insert`         | Insert a new project part.        |
| `part insert-process` | Process pending part insertions.  |

### Assembly and compilation

| Command           | Description                         |
| ----------------- | ----------------------------------- |
| `master assemble` | Assemble manuscripts into Markdown. |
| `master compile`  | Compile the master document to ODT. |
| `master build`    | Assemble and compile the project.   |

### Utilities

| Command         | Description                       |
| --------------- | --------------------------------- |
| `image convert` | Convert an image to JPEG or PNG.  |
| `reference`     | Display the formatting reference. |

## ⚙️ Global options

| Option          | Description                   |
| --------------- | ----------------------------- |
| `--verbose, -v` | Display detailed information. |
| `--help, -h`    | Display command help.         |

Global options are available across all commands.

```bash
writeit master build ./books/my-first-novel --verbose
```

Use the built-in help for additional information:

```bash
writeit --help
writeit project --help
writeit manuscript --help
writeit part --help
writeit master --help
```

## Philosophy

**Write in Markdown. Organize with WritΞIt.**

WritΞIt focuses on project organization rather than text editing.

Writers remain free to choose their own editor, manage their
files locally, use their preferred version control workflow,
and maintain full control over their manuscripts.

No proprietary manuscript format. No cloud dependency.
No vendor lock-in.
