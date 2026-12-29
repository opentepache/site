---
title: Check the style of your writing with Vale
description: Catch repeated words, wordy phrases and inconsistent names in your documentation, with rules that your team writes and keeps in the project.
packages: [vale]
tested: {vale: 3.33.2}
updated: 2026-12-28
---
A team that writes documentation ends up repeating the same review comments: that phrase is too long, the product name takes a capital letter, a word appears twice. Vale applies those rules for you. It reads your files, skips code, and lists what does not match the style you chose.

This guide is for people who write documentation in Markdown or similar formats, mostly in English. Vale checks your text on your machine. One section downloads a public style guide, which needs a network connection.

## Set up a sample document

Vale needs two things: a configuration file, `.vale.ini`, and a folder for styles, which are sets of rules. The sample document has some mistakes on purpose:

```sh
mkdir -p ~/vale-demo/styles && cd ~/vale-demo
cat > guide.md <<'EOF'
# Install guide

In order to start, simply run the setup script.
Then utilize the the `utilize` command.

    utilize --help

The server was restarted by the admin.
Zumbra reads the file. Restart zumbra after each change.
EOF
cat > .vale.ini <<'EOF'
StylesPath = styles
MinAlertLevel = suggestion

[*.md]
BasedOnStyles = Vale
EOF
```

In the configuration, `StylesPath` is the styles folder and `MinAlertLevel` is the least serious kind of notice to show. Under `[*.md]`, `BasedOnStyles` lists the styles applied to Markdown files. `Vale` is the one built in.

## Check a document

```sh
vale guide.md
```

```text
 guide.md
 4:14  error  'the' is repeated!             Vale.Repetition 
 9:1   error  Did you really mean 'Zumbra'?  Vale.Spelling   
 9:32  error  Did you really mean 'zumbra'?  Vale.Spelling   

✖ 3 errors, 0 warnings and 0 suggestions in 1 file.
```

Each line has the line and column, the severity, the message and the rule that produced it. The `utilize` in backticks and in the indented block is not checked, because Vale knows it is code.

## Write your own rules

A rule is a small YAML file inside a style folder. An `existence` rule flags any of the words in `tokens`. A `substitution` rule suggests a replacement for each entry in `swap`. In both, `%s` in the message is filled with the words involved.

```sh
mkdir -p styles/Team
cat > styles/Team/Filler.yml <<'EOF'
extends: existence
message: "Remove '%s'."
level: warning
ignorecase: true
tokens:
  - simply
  - obviously
  - very
EOF
cat > styles/Team/Words.yml <<'EOF'
extends: substitution
message: "Use '%s' instead of '%s'."
level: error
ignorecase: true
swap:
  utilize: use
  in order to: to
EOF
sed -i 's/^BasedOnStyles = .*/BasedOnStyles = Vale, Team/' .vale.ini
vale guide.md
```

```text
 guide.md
 3:1   error    Use 'to' instead of 'In order to'.  Team.Words      
 3:20  warning  Remove 'simply'.                    Team.Filler     
 4:6   error    Use 'use' instead of 'utilize'.     Team.Words      
 4:14  error    'the' is repeated!                  Vale.Repetition 
 9:1   error    Did you really mean 'Zumbra'?       Vale.Spelling   
 9:32  error    Did you really mean 'zumbra'?       Vale.Spelling   

✖ 5 errors, 1 warning and 0 suggestions in 1 file.
```

There are three levels: `suggestion`, `warning` and `error`. Keep `error` for what must be fixed before publishing.

## Accept the names your project uses

The built-in spell checker does not know your product names. Add them to a vocabulary, a list of accepted words with one entry per line:

```sh
mkdir -p styles/config/vocabularies/Docs
echo 'Zumbra' > styles/config/vocabularies/Docs/accept.txt
sed -i 's/^MinAlertLevel = .*/&\nVocab = Docs/' .vale.ini
vale guide.md
```

```text
 guide.md
…
 4:14  error    'the' is repeated!                  Vale.Repetition 
 9:32  error    Use 'Zumbra' instead of 'zumbra'.   Vale.Terms      

✖ 4 errors, 1 warning and 0 suggestions in 1 file.
```

The name is no longer reported as a mistake. Vale now also checks that you write it as in the list, so the lowercase `zumbra` gets a different message.

## Use a published style guide

Instead of writing every rule, you can start from a shared package. `Packages` names it and `vale sync` downloads it into the styles folder. Here it is the style based on the guide Google publishes for developer documentation:

```sh
sed -i 's/^Vocab = .*/&\nPackages = Google/' .vale.ini
sed -i 's/^BasedOnStyles = .*/&, Google/' .vale.ini
vale sync
vale guide.md
```

```text
…
 SUCCESS  Synced 1 package(s) to '/home/ana/vale-demo/styles'.

 guide.md
…
 8:12  suggestion  In general, use active voice instead of passive voice ('was restarted').  Google.Passive      
 8:33  warning     Use 'administrator' instead of 'admin'.                                   Google.WordListCase 
…
✖ 4 errors, 3 warnings and 1 suggestion in 1 file.
```

The new lines come from the `Google` rules. The package is updated over time, so your results may differ. You can turn off a rule you disagree with by adding a line such as `Google.Passive = NO` under `[*.md]`.

## Run it in a script or in CI

`--output=line` prints one notice per line, which other programs can read. `--minAlertLevel=error` hides warnings and suggestions:

```sh
vale --output=line --minAlertLevel=error guide.md
echo "status: $?"
```

```text
guide.md:3:1:Team.Words:Use 'to' instead of 'In order to'.
guide.md:4:6:Team.Words:Use 'use' instead of 'utilize'.
guide.md:4:14:Vale.Repetition:'the' is repeated!
guide.md:9:32:Vale.Terms:Use 'Zumbra' instead of 'zumbra'.
status: 1
```

The status is 1 when there is at least one error and 0 when there are only warnings or suggestions. A status of 2 means Vale could not run, for example because the configuration is wrong. Commit `.vale.ini` and your own styles so that everyone checks against the same rules.

## Common problems

**Vale cannot find its configuration.** It looks for `.vale.ini` in the current folder and the ones above it. Run it inside your project or pass `--config`. The `--no-global` option used here ignores a personal configuration, so you see what a colleague without one would see:

```sh
cd /tmp
vale --no-global ~/vale-demo/guide.md
cd ~/vale-demo
```

```text
E200 [.vale.ini not found] Configuration error

no .vale.ini here or in a directory above; add one, or name one with --config
…
```

**It says `0 files`.** No section of `.vale.ini` covers that kind of file, so nothing was checked:

```sh
echo 'We utilize it.' > notes.txt
vale notes.txt
```

```text
✔ 0 errors, 0 warnings and 0 suggestions in 0 files.
```

Add a section for it:

```sh
printf '\n[*.txt]\nBasedOnStyles = Team\n' >> .vale.ini
vale notes.txt
```

```text
 notes.txt
 1:4  error  Use 'use' instead of 'utilize'.  Team.Words 

✖ 1 error, 0 warnings and 0 suggestions in 1 file.
```

**Correct words are reported as misspelled.** The built-in dictionary is English. Text in another language gets notices like these:

```sh
echo 'El archivo no existe.' > aviso.md
vale aviso.md
```

```text
 aviso.md
 1:4   error  Did you really mean 'archivo'?  Vale.Spelling 
 1:15  error  Did you really mean 'existe'?   Vale.Spelling 

✖ 2 errors, 0 warnings and 0 suggestions in 1 file.
```

Turn the spelling rule off for those files. Your own rules keep working in any language you write them for:

```sh
printf '\n[aviso.md]\nVale.Spelling = NO\n' >> .vale.ini
vale aviso.md
```

```text
✔ 0 errors, 0 warnings and 0 suggestions in 1 file.
```

## Next steps

- [Vale documentation](https://docs.vale.sh/), with every kind of rule.
- [Source code and release notes](https://github.com/vale-cli/vale).
