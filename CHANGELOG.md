# Changelog

## Unreleased
* Improved ternary branches to sit one level deeper below a condition broken at its operators
* Improved an assigned argument, like `$rows = [`, to hug the way its value does
* Improved a keyed single-row array, like `['data' => [`, to keep the author's hug
* Improved `fn ($page) => $page` with its chain below to keep that shape
* Fixed Statamic Antlers templates (`.antlers.html`) being formatted as HTML
* Fixed the blank line between `switch` cases being dropped
* Fixed SVG `<tspan>` and `<textPath>` breaking up a `<text>` line
* Fixed a call on an unwrapped `new Foo()` changing on a second run
* Fixed an arrow chain past a subscript, like `$p->a()[0]->b()`, hanging at the call's indent

## Version 0.15.0 (2026-11-27)
* Improved a directive argument that spans lines to always break the layout around it
* Improved color detection for `FORCE_COLOR`, `TERM=dumb` and Composer scripts under Git Bash
* Fixed an anonymous class losing its hug as a call's last argument, like `Livewire::test(new class extends Component {`
* Fixed an arrow function losing its hug when its body passes a heredoc, like `->tap(fn ($b) => $b->script(<<<JS`
* Fixed a one-line docblock closed by `**/` gaining a stray `* */`
* Fixed a ternary breaking apart when its else opens a block beside a variable, like `return $c ? $item : [`
* Fixed chains and calls like `)->filter($a, fn ($v) => [`, `->handler()(function () {` and `$a % make($b)(` changing on a second run
* Fixed a tag named by an echo, like `<{{ $tag }}>`, pairing differently once its echo is formatted
* Fixed a multi-line `:class` binding not being re-indented like `x-bind:class`
* Fixed a comment before a destructured array value, like `[$a] = /* c */ [0]`, being written twice
* Fixed an assignment after an operator, like `$a && $b = foo()`, parsing with the wrong target
* Fixed calls on numbers, like `0(1)`, and other dereferences PHP rejects being accepted
* Fixed a blank line beside a top-level JSONC comment, like a `tsconfig.json` header, being dropped
* Fixed a multi-line attribute value drifting right when its attribute moves off the tag's line
* Fixed a long array key, like `($a[$k] ?? '') => $v`, being broken across lines
* Fixed sorted imports in a mixed PHP and HTML file moving the blank line after `<?php`
* Fixed a comment after an opening `{` or `[`, like `[ // note`, moving to the next line
* Fixed an HTML or Blade comment ending a line, like `<!-- [tl! highlight] -->`, moving to its own line
* Fixed a chain like `collect($a)->map(function () {` … `})->all()` losing its hug as an argument
* Fixed a multi-line trait `use` list being joined onto one line
* Fixed invalid imports like `use A\{};` and `use A, B,;` being accepted

## Version 0.14.0 (2026-11-25)
* Added `formattedElsewhere` to the `laravel-fmt/format` reply for files another tool formats
* Improved a closure after other arguments, like Pest's `it('…', function () use ($x) {`, to stay hugged past the print width
* Improved an arrow function to stay hugged when you break its call over lines, like `each(fn ($u) => $u->notify(`
* Improved a chain whose head you broke over lines, like `Foo::make([` … `])->each(`, to stay hugged as the last argument while its lines fit
* Improved `new Foo(...)` as a call's argument to hug and un-hug the way a call does
* Improved a chain after `throw` to lay out like one after `return`
* Improved `else if` to be written as `elseif`
* Improved `<head>` and `<body>` in Blade to indent under `<html>`, as Laravel's docs write them
* Improved the error for an inline `@php(…)` that a later `@endphp` closes, naming both lines
* Improved Pennant's `@feature` and `@featureany` blocks to indent without a `blockDirectives` entry
* Improved Markdown `html` code blocks holding a Blade block like `@foreach` to format as Blade
* Improved long CSS selectors to break at combinators, then inside `:is()` or `:not()`
* Fixed an array holding only a comment breaking the call around it instead of hugging, like `json([ // ... ])`
* Fixed a hugged arrow function or closure running past the print width, or breaking its body where the arrow fits on a line of its own, like `])->each(fn ($i) =>` and `$this->query()->map(fn ($x) =>`
* Fixed a call breaking its own arguments to keep the arrow function or closure after it hugged, like `wrap($a, $b)->each(fn ($i) =>`
* Fixed nested arrow functions hugging both calls or breaking the inner one first, like `outer(fn () => $x->each(fn ($y) =>`
* Fixed a last call like `->map(fn ($x) => $x->go($a, $b))` breaking its arguments where moving the call to its own line keeps it whole
* Fixed an operator dropping to its own line after a call, like `)->key === $role` or `) === -1`
* Fixed calls after a multi-line call's `)` or `])` dropping to their own lines inside another call, an array value or an arrow body, like `)->map($a)->all(),`
* Fixed a chain argument double-indenting or running one column past the print width, like `switchTeam($user->ownedTeams()->create([`
* Fixed a call ending in an array after `??` or `? … : null` running one column past the print width
* Fixed a closure with one long parameter, like `function (LongType $x): void {`, running past the print width
* Fixed a comment after the last of several imports moving behind `?>` into the HTML
* Fixed output changing on a second run for a block comment before `)`, a line comment in an argument after a multi-line string, and a method chain after `|>`
* Fixed deeply nested calls, arrays and arrow functions taking seconds to format
* Fixed a multi-line Blade element folding onto one line when text touches an echo, like `{{ $a }}: {{ $b }}`
* Fixed a multi-line `<title>` keeping its old indent when re-indented
* Fixed an HTML comment on its own line inside an element being pulled onto the tag's line
* Fixed top-level text in HTML files dropping a blank line or breaking before an inline element
* Fixed a space added before `,` or `)` after a block comment in Alpine values, like `/* ... */ ,`
* Fixed spaces kept inside parentheses in CSS selectors and at-rules, like `:not( .a )`
* Fixed `types_spaces` in `pint.json` being ignored, so `int | string` lost its spaces
* Fixed `quoteStyle` and Prettier's `singleQuote` switching HTML, Blade and XML attributes to single quotes
* Fixed a monorepo's root `.prettierignore` and `pint.json` excludes being skipped inside a package with its own `composer.json`
* Fixed the language server sending edits some editors apply wrongly when a file's last line changes
* Fixed the language server formatting before `initialize` and accepting a second `initialize`

## Version 0.13.0 (2026-11-18)
* Added formatting of `.webmanifest` files as JSON
* Added formatting of dotfiles and hidden folders, like `.github/workflows`, skipping version control folders
* Added `.idea`, `.phpstorm.meta.php`, `.vite`, `.claude/worktrees` and Laravel Boost's agent skill copies to the default ignores
* Improved `.eslintrc.json`, `.markdownlint.json`, `.oxlintrc.json`, `opencode.json` and `.zed` settings to keep their comments, like `tsconfig.json`
* Improved YAML mappings and lists behind an anchor or tag, like `x-php: &php` in docker-compose, to be formatted instead of kept as written
* Improved long CSS function calls like `linear-gradient(...)` to break one argument per line
* Improved CSS values written one item per line like a Prettier-formatted `box-shadow` to stay that way
* Fixed YAML comments after the last item of a nested block, like a commented-out workflow step, moving to column 0
* Fixed a YAML value on the line below its key, like `&a: 1` or `? a`, being moved onto the key's line
* Fixed YAML block scalars below a tag, anchor or `?` losing kept line breaks, trailing spaces or lines holding only spaces or a `#`
* Fixed a YAML file with a byte order mark after a blank line changing its value
* Fixed a YAML block scalar header with a comment glued to it, like `>#note: x`, being read as a key
* Fixed a Markdown HTML block indented with a tab inside a nested list moving into the inner list item
* Fixed a Markdown line continuing a quote or list item getting a backslash that paired backticks or tildes, broke a code span, or turned a heading below it into text
* Fixed code in a Markdown fence with Windows line endings changing on a second run
* Fixed CSS declarations inside a block running past the print width by the indent
* Fixed a space after `(` in CSS values, like `rgb( 0, 0, 0)` being kept
* Fixed a CSS selector starting with `--` like `--x > .a:hover` being read as a custom property

## Version 0.12.0 (2026-11-16)
* Improved a closure after `??`, `?:` or another operator to stay on the operator's line, like `$a ?: function () {`
* Optimized formatting of deeply nested chains and arrow functions
* Fixed a closure holding only a comment breaking the call around it instead of hugging
* Fixed nested chains with a hugged closure or arrow function changing their layout on a second run
* Fixed a Blade element with a broken open tag and a multi-line echo changing its layout on a second run
* Fixed `yield from` with a comment between the keywords being reported as invalid PHP
* Fixed the expression after `yield from` being left unformatted
* Fixed the closing `?>` being removed from files that mix PHP with HTML
* Fixed chain links after `??` getting one indent level more than Pint's `method_chaining_indentation`
* Fixed an operand on the closing line of a broken call, array or closure being indented two levels instead of one
* Fixed an operand holding a comment keeping its old indent when its operator moved to a new line
* Fixed `f([, $b])` and `[...$a] = $x` being formatted instead of reported as invalid PHP
* Fixed anonymous class constructor arguments being broken across lines where Pint's `class_definition` joins them
* Fixed an array inside the last argument losing its indent when the first argument is an array, like `f([...], $a->b->c([...]))`
* Fixed published mail component templates getting indented, which turned parts of Markdown emails into code blocks

## Version 0.11.0 (2026-11-12)
* Added PHP 8.6 partial function application, like `f(?, 1)`, `f(a: ?)` and `f(1, ...)`
* Improved `endif`, `endforeach` and the other alternative syntax ends to get a `;` before `?>`, like other statements
* Improved PHPDoc formatting to include `@extends`, `@implements`, `@use` and similar type tags
* Fixed `$item::$$property` and `self::${$name}` being reported as invalid PHP
* Fixed a PHP 8.5 attribute on a constant, like `#[Deprecated] const A = 1;`, being reported as invalid PHP
* Fixed `clone(...)` being reported as invalid PHP
* Fixed `const`, `use` or `namespace` inside a function, block or another namespace being formatted instead of reported as invalid PHP
* Fixed an `endwhile`, `endif` or commented loop ended by `?>` becoming invalid PHP when the surrounding loop gains braces
* Fixed an unclosed PHP tag with a `?>` in a string breaking the next close tag on a second run
* Fixed some concatenations, comparisons, pipes and operators before a multi-line call changing their layout again on a second run
* Fixed a comment written `/**text */` with no space becoming a doc comment that reflection and PHPDoc tools read
* Fixed a comment before the `;` of a multi-line statement inside a closure argument being deleted
* Fixed comments next to a parameter's comma moving to its other side or changing order, which in PHP 8.6 can document a different parameter
* Fixed a comment before a parameter's comma leaving the whole function unformatted
* Fixed a comment on its own line above a parameter being pulled onto the parameter's line
* Fixed a second comment before the `)` of a broken call or parameter list being moved to the start of the line
* Fixed PHPDoc text after a type, like `string [optional]`, `Foo <Bar>`, `int |string` or `T is int?string:bool`, being reformatted as part of the type
* Fixed an empty PHPDoc `array{}` becoming `array{,` when its line breaks
* Fixed `<span> </span>` losing its space in Blade and HTML, which joined the words around it
* Fixed a blank line between a top-level Blade echo and text collapsing to a space
* Fixed Blade files with no HTML, like plain-text emails and Markdown views, being reindented, which changed their output
* Fixed range formatting dropping an HTML element or breaking a Markdown fence, list item or YAML block scalar
* Fixed an unreadable folder stopping the whole run; it is now reported and the rest formatted
* Fixed error messages naming the same path twice, like `stat x: stat x: permission denied`

## Version 0.10.0 (2026-11-10)
* Improved `laravel-fmt.json` to reject duplicate keys, wrong-case keys like `PrintWidth`, `null` and invalid UTF-8
* Improved the error for a wrong value in `laravel-fmt.json`, `pint.json` or `mago.json` to name its key, like `preset must be a string`
* Improved `devcontainer.json` and `.vscode/*.json` to be formatted as JSONC
* Improved JSONC to keep a trailing comma in a multi-line list
* Fixed `pint.json`, `composer.json`, `package.json` and `mago.json` keys matching in any case, like `"Preset"` for `preset`
* Fixed JSON that is not UTF-8 being formatted instead of reported
* Fixed a flat JSON array or object before a comma going one column past `printWidth`
* Fixed JSONC comments around a comma swapping places
* Fixed invalid YAML like `branches: [main]tags: [v1]`, `-\tname: x` or `--- a: b` being reshaped instead of reported
* Fixed YAML block scalar lines holding only tabs or spaces being removed
* Fixed XML attributes with spaces around `=` being reported as invalid
* Fixed XML text gaining indent after `laravel-fmt-ignore` or before a close tag
* Fixed invalid XML like `<a b="1"c="2"/>` or a bare `&` being formatted instead of reported
* Fixed Markdown lines like `<a name="x"></a>`, `<A`, or `    - e` under a list item being read as an HTML block or list
* Fixed a backslash added to a Markdown line inside a code span or HTML tag, or before `***`, changing the text
* Fixed a Markdown table header cell holding only `-` turning into a second delimiter row
* Fixed Markdown code and HTML in list items and quotes losing blank lines, tabs or indent
* Fixed Markdown link definitions like `[a]: <b>(c)` or `[a]: b (()`, or the line under one, changing meaning
* Fixed Markdown headings, code block info strings and link labels losing a no-break space at their edge
* Fixed Markdown with CR-only line endings losing the blank line between link definitions
* Fixed a YAML `|+` code block in Markdown losing a trailing blank line on each run
* Fixed Pint's `per`, `psr12` and `symfony` presets, rule sets like `@PER-CS` and the order of `pint.json` rules not matching Pint
* Fixed a Pint rule set to `true` or only partly configured keeping the preset's options
* Fixed `ordered_imports` with `sort_algorithm: none` still sorting imports
* Fixed laravel-fmt and Pint's `psr12` and `symfony` presets undoing each other's empty bodies and `new class ()`
* Fixed `pint.json` with `"rules": []` being rejected and an unknown preset being accepted
* Fixed `.prettierrc.json` being read as YAML and a byte order mark in `.prettierrc` dropping the first option
* Fixed Prettier options like `"tabWidth": "4"` being misread or ignored instead of reported
* Fixed an empty `"prettier"` key in `package.json` hiding `.prettierrc`, and a shared config in `.prettierrc` being reported as invalid
* Fixed Prettier `overrides` globs like `./src/*.php` or `!*.md` matching other files than Prettier does
* Fixed Mago values like `same_line`, `Crlf`, `"preserve"` or the `pint` preset being ignored or refused
* Fixed Mago's `tempest` and `hack` presets missing and its `inline-empty-*-braces` settings being ignored
* Fixed Mago settings that Mago itself rejects being accepted
* Fixed a `mago.toml` without a `[formatter]` table letting a parent folder's Mago config apply

## Version 0.9.0 (2026-11-07)
* Updated Tailwind to 4.3.5
* Improved multi-line Alpine attribute values to be spaced like single-line ones and indented by their bracket nesting
* Improved `<script>` bodies without Blade blocks like `@if` to be indented by their bracket nesting
* Improved `:` bindings like `:class` on plain HTML tags to be spaced like their `x-bind:` form
* Improved `.html` files to keep a paragraph holding a custom element on one line, as Blade does
* Fixed a Blade comment in an Alpine attribute being spaced apart
* Fixed `const`, `let` and `var` losing their space before `[` in Alpine attributes
* Fixed `-- >` in an Alpine attribute being joined into `-->`
* Fixed strings in an Alpine attribute being spaced apart after a `/` that follows a property named like a keyword, such as `cache.delete / 2`
* Fixed a `<script>` in a CRLF file with a backslash-continued string moving one level on the second format
* Fixed Tailwind sorting treating a bare utility name like `row` or `text` as a class
* Fixed Tailwind sorting moving `!p-3` and older utilities like `break-words` to the front
* Fixed Tailwind sorting placing theme values like `bg-brand` before the built-in ones
* Fixed `@apply` in a stylesheet without Tailwind v4 getting spaces after commas, which split classes like `shadow-[0_1px_rgba(0,0,0,0.1)]`
* Fixed a custom property whose value holds `{}`, such as `--x: {{a}}`, failing to parse
* Fixed an empty fallback like `var(--tw-blur,)` getting a space before its `)`
* Fixed `.html` files getting a visible space at the edge of an inline or custom element
* Fixed `.html` files adding spaces to a multi-line attribute value that ends in a line break
* Fixed the error for a file that cannot be written saying `open` twice

## Version 0.8.0 (2026-11-03)
* Added a `laravel-fmt/format` request to `laravel-fmt lsp` that formats the text it is sent, so editor plugins do not have to open the file
* Improved Tailwind sorting to follow Tailwind 4.3.4 and accept any number of `@custom-variant`s and custom breakpoints in a stylesheet
* Optimized `laravel-fmt lsp` to look up a file's config once when an editor asks for its line ending
* Fixed `laravel-fmt lsp` converting the line endings of a file it could not format or was not given
* Fixed `laravel-fmt lsp` exiting on a message that is not valid JSON
* Fixed `laravel-fmt lsp` answering requests after an editor asked it to shut down
* Fixed `laravel-fmt lsp` replying to a request method sent as a notification
* Fixed `laravel-fmt lsp` running out of memory on a corrupted message header
* Fixed `laravel-fmt lsp` range formatting reaching past the selected lines when a range position is out of bounds
* Fixed `laravel-fmt lsp` on macOS and Linux reading a folder named like `a:b` as a Windows drive
* Fixed a named file or folder with brackets like a Folio `[id].blade.php` being read as a glob, which formatted other files instead
* Fixed a file named twice in different case on Windows or macOS being formatted and counted twice
* Fixed `.gitignore` and `ignore` patterns on Windows and macOS missing a file whose name differs in case
* Fixed `.prettierignore` patterns missing a file whose name differs in case, which Prettier matches
* Fixed a path typed in another case on Windows or macOS keeping that case in the output and the GitLab report, where GitLab could not find the file
* Fixed an accented file name on macOS being formatted twice when named in both of its Unicode spellings
* Fixed `.gitignore` and `ignore` patterns on macOS missing an accented file name stored in its other Unicode spelling
* Fixed an accented file name on macOS reaching the GitLab report in a spelling GitLab could not find
* Fixed a project opened through a symlinked folder or junction formatting no files
* Fixed `--since` and `--staged` in a project opened through a symlinked folder ignoring the `--config` file's `ignore` list
* Fixed a file named twice through a symlinked folder or junction being formatted and counted twice
* Fixed `--diff` run from a subfolder of a Laravel app writing `../` paths that `git apply` rejects
* Fixed "auto" line endings turning a mostly LF file into CRLF when one line ended in CRLF
* Fixed `--staged` with "auto" line endings turning a CRLF working copy into LF under git's `core.autocrlf`
* Fixed `--staged` storing CRLF in the commit when git's line-ending conversion would store LF
* Fixed a Pint `notName` like `legacy*` skipping every file in a folder it matches, which Pint still formats
* Fixed a Pint `notPath` like `tests/Fixtures` missing `tests/FixturesTest.php`, which Pint matches as part of the path
* Fixed Pint `notName` braces like `*.{stub,tpl}.php` and plain regexes like `/Models/` in `notName` or `notPath` being ignored
* Fixed arbitrary Tailwind values like `text-[10dvh]`, `shadow-[0_0_2px_#000]` or `font-[500]` sorting by the wrong property
* Fixed arbitrary Tailwind values like `p-[3px]` sorting ahead of named ones like `p-4`
* Fixed negative and fraction Tailwind classes like `-mt-2` or `translate-x-2/3` sorting as their positive or whole form
* Fixed Tailwind variants like `min-[50rem]`, `@min-[9rem]`, `data-[a]` or `group-hover` sorting in another order than Tailwind's
* Fixed custom Tailwind breakpoints in `px` sorting by width, where Tailwind sorts them before every `rem` one
* Fixed Tailwind classes like `w-[10px]` sorting ahead of `w-[9px]`, which Tailwind compares by number
* Fixed a Tailwind class with a variant Tailwind rejects, like `hover-foo:flex`, `group-md:flex` or a breakpoint the theme removed, being sorted instead of left at the front

## Version 0.7.0 (2026-10-29)
* Improved JSON in a `<script>` with type `application/ld+json`, `application/json`, `importmap` or `speculationrules` to be formatted like any other JSON
* Improved an unclosed string, comment, block or Blade echo in CSS, JSON, XML, HTML or Blade to be reported where it opens instead of at the end of the file
* Improved `init` to write only the schema reference, so the new `laravel-fmt.json` no longer overrides `.editorconfig`, Prettier, Pint or Mago
* Improved `laravel-fmt lsp` to log why it exits when an editor ends it without a shutdown request
* Improved a Markdown code block tagged with a full extension like `blade.php` to be formatted as that file
* Optimized Markdown with nested lists and blockquotes, which formats about a third faster
* Fixed an empty or whitespace-only PHP file being given a lone line break
* Fixed a package nested in a Laravel app ignoring the app's `.prettierignore` and Pint excludes when formatted on save
* Fixed `--stdin-filepath` relative to a subfolder applying HTML layout to a Laravel Boost guideline
* Fixed `--stdin-filepath` holding `*` or `?` failing inside a project on Windows instead of formatting as it does outside one
* Fixed Markdown with nested blockquotes and lines that continue a quote without `>` hanging for minutes
* Fixed a PHP code block in Markdown with a lone CR in a string changing layout on a second run
* Fixed a form feed in a CSS value, selector or at-rule leaving the surrounding spacing uneven
* Fixed a file with CR-only line endings reporting parse errors on the wrong line, and CSS and JSON in one losing their blank lines, line breaks and comment indentation

## Version 0.6.0 (2026-10-28)
* Added support for Mago's `extends`, so formatter settings from a shared Mago config are used
* Added detection of `mago.yaml`, `mago.yml`, `mago.json` and `mago.dist.*` configs
* Added support for Pint's `extend`, so rules and excludes from a shared `pint.json` are used
* Added support for a Prettier config in `package.yaml`
* Added `laravel-fmt-ignore` comments in JSONC files like `tsconfig.json`
* Improved YAML formatting to cover a value on the line below its key, a plain value that runs onto more lines, a `- - a` nested list and a file that is one flow collection, which were left unformatted
* Fixed a parent folder that can be entered but not listed, like a `0711` home folder, failing the run
* Fixed a no-break space between XML elements, or as a Livewire component's whole template, being removed
* Fixed Tailwind class sorting keeping the spaces at the edges of a Blade `class` value, and of a one-class HTML value
* Fixed an `.editorconfig` saved with a BOM losing its `root = true` or its first section
* Fixed an invalid `package.json` failing the run instead of being passed over, as Prettier does
* Fixed a shared Prettier config named in `package.json` being skipped for a `.prettierrc` Prettier itself would ignore
* Fixed `init` run from a subfolder of a Laravel app writing a `laravel-fmt.json` that is never read
* Fixed a Blade view opening with `<?php if (...): ?>` or `<?php if (...) { ?>` failing as a broken Livewire component
* Fixed deeply nested CSS, HTML, XML or Blade crashing the whole run instead of reporting the file
* Fixed a too-deeply nested JSON or PHP file reporting hundreds of follow-on errors after the depth error
* Fixed a multi-line YAML flow collection with a comment line holding an apostrophe being rejected as unterminated
* Fixed YAML block scalar lines starting with `#`, like `### Thanks to all contributors!`, being dropped from the text
* Fixed a YAML list item holding an apostrophe, like `- it's`, or a flow mapping, like `- { a: 1 }`, being read as a key and reshaped
* Fixed a multi-line YAML flow collection keeping its old indent when its key moved, which could change its value
* Fixed a YAML mapping with a duplicate key being formatted instead of reported
* Fixed a YAML key indented to no open mapping, like a key lined up under a list item's dash, passing as valid instead of being reported
* Fixed an ignored YAML document with an indented body losing the indent of its first line only
* Fixed XML with CR line endings losing its blank lines and keeping CRs inside text
* Fixed XML element and attribute names with non-ASCII letters, like `<café>`, being rejected
* Fixed a stray character in an XML tag, like the `$` in `<a b="1" $/>`, being silently removed instead of reported

## Version 0.5.0 (2026-10-26)
* Added support for `.prettierrc.toml`
* Added a warning when the project's Prettier config is a JS, TS or JSON5 file, which laravel-fmt can't read
* Improved `--show-config` to show which config each layout setting comes from, and to say when the file is ignored
* Fixed the Prettier config being picked in a different order than Prettier uses when a folder has more than one
* Fixed `.mts` and `.cts` Prettier configs not being found
* Fixed the first pattern of a `.gitignore` or `.prettierignore` saved with a BOM being ignored
* Fixed `.prettierignore` patterns with a leading space or an escaped trailing space not matching
* Fixed a `.gitignore` line longer than 64 KiB failing the run
* Fixed Markdown tables with Chinese, Japanese or Korean text, or decomposed accents, being misaligned
* Fixed JSON with Chinese, Japanese or Korean text staying on one line past the print width

## Version 0.4.0 (2026-10-20)
* Added a `laravel-fmt/endOfLine` request to `laravel-fmt lsp` so editor plugins can apply the project's line ending
* Improved `laravel-fmt lsp` to show a broken config as a message in the editor
* Fixed `laravel-fmt lsp` looking up config in the wrong place for files on a network share or in WSL opened from Windows
* Fixed `laravel-fmt lsp` rewriting every line on each save when a file's line endings differed from the config
* Fixed the kept blank lines of a YAML `|+` or `>+` block being removed when it has an anchor or tag, ends the file, or sits under `laravel-fmt-ignore`
* Fixed trailing spaces being removed from an anchored or tagged YAML block like `key: &a |`
* Fixed the lines of a multi-line template literal in an Alpine or bound attribute being re-indented, which changed the string
* Fixed a Markdown line starting with a code span like ` ```code``` ` getting a backslash that broke the code span
* Fixed `markdown.proseWrap: always` showing a backslash before a `1.` or `1)` it wrapped to the start of a line
* Fixed a comment after the root value in JSON with comments, like `tsconfig.json`, being moved off its line
* Fixed a `+` or a digit in the comment after a YAML block header changing how the block is formatted

## Version 0.3.0 (2026-10-17)
* Added `--reporter gitlab` to write a GitLab Code Quality report with `--check`, so unformatted files show up in merge requests
* Added formatting of PHP, Blade, HTML, CSS, JSON, YAML and XML code blocks in Markdown, including PHP snippets without `<?php`; a block that doesn't parse is kept as written
* Improved `!` in Alpine attributes to keep a space after it (`open = ! open`), following `php.notOperatorSpace` like PHP and Blade echoes
* Fixed comments after the last statement in a `@php` block or a `<?php ?>` block in Blade being removed
* Fixed strings like `"{$a->f("x")}"` failing to format when the code inside `{$...}` has its own quoted string
* Fixed `markdown.proseWrap: always` wrapping text in lists and blockquotes past the print width
* Fixed the blank line before a comment at the end of a PHP file being removed
* Fixed a comment written after a docblock or block comment on the same line being moved onto its own line
* Fixed an unquoted attribute value holding a PHP tag, like `<div x=<?= $a ?>>`, being cut at `?>` and quoted into broken PHP
* Fixed a form feed or vertical tab between PHP tokens being formatted instead of failing, as PHP rejects them
* Fixed a lone `@` in Blade text making the surrounding text change layout on a second run
* Fixed some binary operators, concatenations and destructuring assignments changing layout on a second run
* Fixed lines of a method chain or concatenation after a multi-line operand being indented deeper than the lines before it

## Version 0.2.0 (2026-10-15)
* Added `blade.blankLineBeforeDirectives` to put a blank line before the Blade block directives you list, like `@if` and `@foreach`
* Added support for Pint's `blank_line_before_statement` Blade rule in `pint.json`
* Added Tailwind class sorting in `$attributes->class(...)` and `$attributes->merge(['class' => ...])`, slot attributes included
* Improved dynamic tags like `<{{ $as }}>` to format their attributes and body instead of keeping them as text
* Fixed `<img{!! $attributes !!}>` and other echoes glued to a tag name failing to format
* Fixed dynamic headings like `<h{{ $level }}>…</h{{ $level }}>` failing to format
* Fixed a `@name(` with no closing `)` in an attribute value being rewritten into markup that no longer parses; it now fails with an error
* Fixed Tailwind sorting moving a `(` class next to a bare directive in `class`, where Blade reads it as the directive's arguments
* Fixed an assignment chain after a multi-line list like `[...] = $a = $b` changing layout on a second run
* Fixed a lone carriage return after an echo in an unquoted attribute value turning into a line ending on a second run

## Version 0.1.0 (2026-10-14)
* Initial release
