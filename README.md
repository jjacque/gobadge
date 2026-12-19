# GOBadge
![Coverage](https://img.shields.io/badge/Coverage-85.0%25-brightgreen)

#### 👆 Easily create and insert coverage badge (or any other badge) in your readme with go

Using [https://shields.io](https://shields.io), the executable will generate a coverage badge based on the coverage output. The badge will be inserted near the top of the target file if it doesn't exist, and will be updated if already present.

## How to use
Install the executable
```
go install github.com/jjacque/gobadge@latest
```
Make sure you generate a coverage file with your total coverage, something like
```go
go test ./... -covermode=count -coverprofile=coverage.out fmt
go tool cover -func=coverage.out -o=coverage.out
```

Your output should looks like this, with the total as the last line
```
...
github.com/AlexBeauchemin/go-coverage-badge/gobadge.go:36:	retrieveTotalCoverage	87.5%
github.com/AlexBeauchemin/go-coverage-badge/gobadge.go:53:	updateReadme		80.0%
total:								(statements)		67.4%
```
Then run the executable
```
gobadge -filename=coverage.out
```

## Supported formats

The format is detected from the target file extension unless overridden with `-format`. Unknown extensions default to Markdown.

|Format       |Extensions                    |`-format` value|Badge syntax|
|-------------|------------------------------|---------------|------------|
|Markdown     |`.md`, `.markdown`, `.mdown`, `.mkdn`|`markdown`|`![label](url)`|
|reStructuredText|`.rst`                    |`rst`          |`.. image:: url` directive|
|AsciiDoc     |`.asciidoc`, `.adoc`, `.asc`  |`asciidoc` (`adoc`, `asc`)|`image::url["label"]`|
|Org          |`.org`                        |`org`          |`[[url.svg]]` image link|

## Breaking change: badge URL encoding

Literal dashes in the label or value are now encoded as `--` in shields.io badge URLs (for example `Coverage-Integration` becomes `Coverage--Integration`). This keeps the label, value and color boundaries unambiguous.

Badges created by older versions with a single dash in the label or value use the old encoding and will not be matched when updating. Remove the old badge once or recreate it after upgrading.

## Flags
|Flag                          |Default   |Description|
|------------------------------|----------|-----------|
|filename                      |output.out|File to scan for the coverage total|
|text                          |Coverage  |Left-side content of the badge|
|value                         |          |Right-side content of the badge|
|yellow                        |30        |At what percentage the badge will become yellow instead of red|
|green                         |70        |At what percentage the badge becomes green instead of yellow|
|color                         |          |Force a color for the badge|
|target                        |README.md |Where to insert the badge|
|link                          |          |Optional URL when you click the badge|
|format                        |auto      |Markup format: auto, markdown, rst, asciidoc (adoc, asc), org|

## Examples
```
gobadge -filename=coverage.out
gobadge -text="Go Coverage" -value=55.6% -color=blue -target=OTHER_README.md
gobadge -yellow=60 -green=80
gobadge -color=ff69b4
gobadge -link=https://github.com/project/repo/actions/workflows/test.yml
gobadge -filename=coverage.out -target=README.rst
gobadge -filename=coverage.out -target=README.adoc -link=https://example.com
gobadge -filename=coverage.out -target=DOCS.txt -format=org
```

## TODO

- Add a silent mode with no output to console/stdout
- Allow to specify a line number in the target file for badge creation
- Allow to specify a template to look for in the target file for badge creation
