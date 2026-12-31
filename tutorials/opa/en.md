---
title: Write and test policies with OPA
description: Write rules in Rego, evaluate them against a JSON file, test them and query them over HTTP, with examples you can copy.
packages: [opa]
tested: {opa: 1.23.3}
updated: 2026-12-30
---
Open Policy Agent (OPA) answers questions of the form "is this allowed?". You write rules in a language called Rego, hand it data as JSON, and OPA returns the decision. The rules live in their own files, so you can change them without touching the program that asks.

This guide is for anyone who wants to check configurations or requests against rules of their own. You need no account and no other service. One thing to know: `opa run` asks over the internet for the latest release when it starts, and the `--skip-version-check` option stops that.

## Prepare a policy and a file to check

The policy rejects a service if it has fewer replicas than required or if its image uses the `latest` tag, which does not say what version gets deployed. The minimum is kept in `data.json`, apart from the rules.

```sh
mkdir -p ~/opa-demo/policy && cd ~/opa-demo
cat > policy/deploy.rego <<'EOF'
package deploy

deny contains msg if {
    input.replicas < data.settings.min_replicas
    msg := sprintf("use at least %d replicas", [data.settings.min_replicas])
}

deny contains msg if {
    endswith(input.image, ":latest")
    msg := sprintf("image %s uses the latest tag", [input.image])
}

default allow := false

allow if count(deny) == 0
EOF
cat > policy/data.json <<'EOF'
{"settings": {"min_replicas": 2}}
EOF
cat > service.json <<'EOF'
{"name": "shop", "image": "registry.example.com/shop:latest", "replicas": 1}
EOF
```

Each `deny contains msg if` block adds a message to the `deny` set when all of its conditions hold. `input` is the JSON you are checking and `data` is what gets loaded next to the rules. `allow` is `true` only when there are no messages.

## Ask why something is rejected

`opa eval` evaluates a query. `--data` loads the policy folder, `--input` names the JSON to check, and `--format pretty` prints only the result.

```sh
opa eval --format pretty --data policy --input service.json 'data.deploy.deny'
opa eval --format pretty --data policy --input service.json 'data.deploy.allow'
```

```text
[
  "image registry.example.com/shop:latest uses the latest tag",
  "use at least 2 replicas"
]
false
```

Fix both problems in a copy and ask again. With `--format raw`, the output is the bare value.

```sh
cat > fixed.json <<'EOF'
{"name": "shop", "image": "registry.example.com/shop:1.4.0", "replicas": 3}
EOF
opa eval --format raw --data policy --input fixed.json 'data.deploy.allow'
```

```text
true
```

## Use it as a gate in a script

To stop a script or a CI job you need an exit status. `--fail-defined` makes `opa eval` fail when the query finds something. Here, `deny[msg]` finds something if there is at least one message.

```sh
for file in service.json fixed.json; do
  if opa eval --format raw --data policy --input "$file" \
      --fail-defined 'data.deploy.deny[msg]'; then
    echo "$file: passes"
  else
    echo "$file: rejected"
  fi
done
```

```text
image registry.example.com/shop:latest uses the latest tag
use at least 2 replicas
service.json: rejected
fixed.json: passes
```

The messages come before the verdict on the rejected file. Check the query path: a misspelled one finds nothing, and everything passes.

## Write tests for the rules

A test is a rule whose name starts with `test_`. `with input as` replaces the input for that line only, and `object.union` copies an object while changing some fields.

```sh
cat > policy/deploy_test.rego <<'EOF'
package deploy_test

import data.deploy

good := {"image": "registry.example.com/shop:1.4.0", "replicas": 3}

test_good_service_is_allowed if {
    deploy.allow with input as good
}

test_one_replica_is_denied if {
    not deploy.allow with input as object.union(good, {"replicas": 1})
}

test_latest_tag_is_denied if {
    not deploy.allow with input as object.union(good, {"image": "shop:latest"})
}
EOF
opa test policy
```

```text
PASS: 3/3
```

To see how much of the policy the tests run, add `--coverage`. This command prints the total percentage, which comes at the end of the report.

```sh
opa test policy --coverage --format json | grep '"coverage"' | tail -n 1
```

Run `opa test -v policy` to see the name of each test and how long it takes.

## Check and format the code

`opa check --strict` looks for errors without evaluating anything, such as unused variables, and prints nothing when all is well. `opa fmt` gives the code a single style: `--list` names the files that would change and `--diff` shows the changes without saving them. Rego is indented with tabs, which is why the files above are listed.

```sh
opa check --strict policy
opa fmt --list policy
opa fmt --diff policy
```

Once you agree, `--write` overwrites the files with the new formatting.

```sh
opa fmt --write policy
opa fmt --list policy
```

## Query the policy over HTTP

With `--server`, OPA waits for requests. `--addr localhost:8181` limits connections to your machine; it is the default, but worth spelling out. The server asks for no authentication unless you configure it, so do not expose it on a network.

The path `/v1/data/deploy/allow` matches the `deploy` package and the `allow` rule. The request sends the JSON inside the `input` field. The server log goes to `opa.log`.

```sh
opa run --server --skip-version-check --addr localhost:8181 policy 2> opa.log &
server=$!
sleep 2
printf '{"input": %s}' "$(cat service.json)" |
  curl -s -H 'Content-Type: application/json' --data-binary @- \
  http://localhost:8181/v1/data/deploy/allow
echo
kill "$server"
```

```text
{"result":false}
```

## Common problems

**The answer is `undefined`.** The query points to a rule that does not exist or has no value. Check the package and rule names, and that `--data` points to the right folder.

```sh
opa eval --format pretty --data policy 'data.deploy.alow'
```

```text
undefined
```

**The error says that the `if` keyword is required before the rule body.** The rule uses the syntax from before OPA 1.0, common in old examples. Add `if` before the brace: `allow if {`.

```sh
cat > old.rego <<'EOF'
package old

allow {
    input.user == "ana"
}
EOF
opa check old.rego
```

**A file with a missing field passes.** If `input.replicas` does not exist, the comparison has no value, the block adds no message and the file is allowed. Add a rule that requires the field.

```sh
echo '{"name": "shop", "image": "registry.example.com/shop:1.4.0"}' > partial.json
opa eval --format raw --data policy --input partial.json 'data.deploy.allow'
cat > policy/required.rego <<'EOF'
package deploy

deny contains "replicas is missing" if not input.replicas
EOF
opa eval --format raw --data policy --input partial.json 'data.deploy.allow'
```

```text
true
false
```

**It fails with `merge error`.** Given a folder, OPA loads every `.rego`, `.json` and `.yaml` file in it, and two of them set the same field to different values. Keep only rules, tests and data in the policy folder, and keep the JSON files you check outside it, as in this example.

## Next steps

- [The OPA documentation](https://www.openpolicyagent.org/docs).
- [The Rego reference](https://www.openpolicyagent.org/docs/policy-language), the policy language.
- Run `opa eval --help` to see the output formats and the other options.
