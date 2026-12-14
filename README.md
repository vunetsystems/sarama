# VuNet Sarama fork (Beats 8.12 only)

This repository is VuNet's fork of [elastic/sarama](https://github.com/elastic/sarama). It exists for one purpose: to carry fixes needed by the **Beats 8.12 line of vubeats** (healthbeat, logbeat and eventlogbeat built from `vunetsystems/vubeats` branch `release/3.2-old-8.12`) that Elastic fixed only in newer versions of their fork.

**The 9.x line does not use this repository.** `release/3.2`, `develop` and other 9.x branches of vubeats depend on `github.com/elastic/sarama` directly and must keep doing so.

## Why this fork exists

Beats 8.12 imports `github.com/Shopify/sarama` and, through a `replace` directive in vubeats `go.mod`, uses Elastic's fork at commit [`ebc2b0d8eef3`](https://github.com/elastic/sarama/commit/ebc2b0d8eef3) (March 2022). Elastic no longer updates that commit. Fixes Elastic made later exist only in the commits used by Beats 9.x, so the 8.12 line needs its own copy to patch.

## Where it came from

- Forked from `elastic/sarama`.
- Branch `beats-8.12` starts at `ebc2b0d8eef3`, the exact commit vubeats 8.12 used before this fork.
- Branch `beats-fork` is an unmodified copy of Elastic's default branch from when the fork was created. No vubeats build uses it.

## VuNet patches on `beats-8.12`

| Ticket | Change | Pull requests |
| --- | --- | --- |
| [VUQA-7333](https://vunetsystems.atlassian.net/browse/VUQA-7333) | Close and deregister a broker whose metadata request hit EOF (for example a TLS handshake that a proxy closed while Kafka was down), so the client stops retrying a dead connection and recovers after the outage. Elastic made the same change in their later fork, used by Beats 9.x. | [sarama#2](https://github.com/vunetsystems/sarama/pull/2), [vubeats#111](https://github.com/vunetsystems/vubeats/pull/111) |

## Keeping this in sync with Elastic

The source of truth is **Elastic's fork, not the upstream Sarama project** (now `IBM/sarama`, formerly `Shopify/sarama`). Elastic carries Beats-specific patches on top of upstream, and vubeats relies on them.

- `beats-8.12` stays at Elastic's `ebc2b0d8eef3` plus the VuNet patches listed above. Do not merge newer Elastic or upstream releases into it: that would move the 8.12 line onto Sarama code it was never tested with.
- When a new 8.12 problem is found, first check whether Elastic already fixed it in `elastic/sarama` (`beats-fork`). If so, cherry-pick that commit onto `beats-8.12` and reference it. Write a VuNet patch only when Elastic has no fix.
- Every change goes through a pull request against `beats-8.12`, with a regression test, and adds a row to the table above.
- Merge with a merge commit, not squash or rebase, so the commit vubeats pins stays on the branch.
- Retire this repository when vubeats drops the 8.12 line.

## Pointing vubeats 8.12 at a new commit

After a change merges into `beats-8.12`, run this in vubeats on a branch from `release/3.2-old-8.12`:

    go mod edit -replace github.com/Shopify/sarama=github.com/vunetsystems/sarama@<commit hash>
    go mod tidy
    make notice

The module path stays `github.com/Shopify/sarama`, because Beats 8.12 imports that path. Go records the commit as a pseudo-version, for example `v0.0.0-20261214102147-d5a939442d7f`.

---

*Elastic's original README follows, kept for reference. Its branch and update instructions describe Elastic's repository, not this one.*

## Sarama fork for Beats

This repository holds the version of Sarama shipped with Beats, which sometimes includes bug fixes that have not yet reached an official Sarama release. The Beats package links against the `beats-fork` branch.

### Current state

The current baseline Sarama version is `v1.29.1`.

The additional patches applied to this version are:
- A fix for exponential backoff when a Kafka broker is down ([issue](https://github.com/Shopify/sarama/issues/1719), [pull request](https://github.com/elastic/sarama/pull/10), [upstream pull request](https://github.com/Shopify/sarama/pull/1720))
- Report common unrecoverable connection / authentication errors ([issue](https://github.com/elastic/beats/issues/26294), [pull request](https://github.com/elastic/sarama/pull/15))

### Updating this repository

#### Adding a new fix

If a new fix needs to be applied, open a pull request against the `beats-fork` branch of this repository. The fix should go through standard code review and should include an update to the "Current state" section of the `README.md`, linking to details of the change.

#### Syncing with a more recent upstream

This fork does not always sync against the latest Sarama release. However, the intent is to stay as close to the current release as makes sense based on known issues and testing constraints.

Updates should always target an explicit release tag. To perform the update, first create your own fork of sarama with the "Fork" icon at the top right, then run the following from the command line:

    # Clone the repository locally, pointing at your own fork
    git clone git@github.com:[YOUR USERNAME]/sarama.git

    # Add links back to the Elastic and Shopify repositories so
    # we can merge between them, and run git fetch so we can
    # access the version tags.
    git remote add upstream git@github.com:elastic/sarama.git
    git remote add shopify git@github.com:Shopify/sarama.git
    git fetch --all

    # Check out the current Elastic fork and use it as a baseline
    # for a new local branch called "version-upgrade"
    git checkout upstream/beats-fork
    git checkout -b version-upgrade

    # Merge the target version into your new branch (replace
    # the version tag as appropriate).
    # If the new version conflicts with the outstanding bug
    # fixes, you will need to resolve those conflicts in this
    # step.
    git merge v1.26.4

    # Push the update back to your fork on github.
    git push --set-upstream origin version-upgrade

After this, open a regular pull request as in the previous section, remembering to update `README.md` to reflect the new baseline version.

#### Updating the Beats repository

After a new fix or update, the Beats repository needs to be updated to point to the new version. You should almost always target the most recent commit in the [commits list for the `beats-fork` branch](https://github.com/elastic/sarama/commits/beats-fork) unless that would disrupt an impending release. Copy the commit hash (with the copy icon or by clicking through to the commit itself), then from a local branch of the Beats repository:

    go mod edit -replace github.com/Shopify/sarama=github.com/elastic/sarama@[commit hash]
    make notice

(When backporting to 7.8 or earlier you will also need to run `mage vendor` and then rerun `make notice` in the backport branch.)

You can then commit the results and submit a PR against the Beats repository, remembering to backport if appropriate. Pull requests MUST include the commit summary they target in their description, e.g.:

"This PR updates Sarama to the current Elastic fork, targeting the commit:

```
commit 123456789abcdefdf68d97cd255ebc039d36e88c (HEAD -> beats-fork, upstream/beats-fork)
Author: Someone <someone@somewhere.com>
Date:   Wed Jun 10 16:19:46 2020 -0400

    Apply some sort of fix
```
"

(This information is technically redundant, but makes it much easier for code reviewers to confirm that the right version is being applied.) See this [example PR](https://github.com/elastic/beats/pull/19527).

#### What Sarama version is Beats linked to?

In any Beats branch, you can find the baseline Sarama version and any additional patches by checking the commit hash in the module configuration:

```
> grep Shopify/sarama go.mod

        github.com/Shopify/sarama v0.0.0-00010101000000-000000000000
        github.com/Shopify/sarama => github.com/elastic/sarama v1.19.1-0.20200625133446-b4d980d71f60
```

**Important**: the tag prefix on the Sarama fork, `"v1.19.1"` in this case, comes from internal interaction between git and go modules, and has no human-discernible connection to the deployed version!

To get the real answer, copy the hash at the end of the line (`b4d980d71f60` in this example), and check the repository status at that hash by opening `https://github.com/elastic/sarama/tree/[hash]`. The `README.md` at the bottom of that page will list the base version and patches that were in effect in its "Current state" section.

If there is no second line when you check `go.mod`, then the fork is not in use, and the current Sarama version is whatever is referenced by the tag at the end of the Sarama line.

#### Turning the fork on / off in Beats

When a mainline Sarama release includes all fixes we need, we should generally prefer to link directly to it instead of using the fork. To do this:

- Submit a PR against the `beats-fork` branch, updating it to the new target version and reverting any remaining custom patches (see the instructions above). This is to make sure the fork is left in a clean state if it needs to be turned on again in the future.
- In the Beats repository:
  * select the new Sarama version with:

        go get github.com/Shopify/sarama@v1.2.3    [replace tag with the real target version]
  * Edit `go.mod` manually to remove the line `github.com/Shopify/sarama => github.com/elastic/sarama...`
  * Reload the linked version by running `mage vendor` and `mage update`
  * Commit the results and submit the resulting PR

Once this is done, the fork can be reenabled at any time by following instructions in the previous sections to update the fork and reference it from Beats.

Original `README.md` follows:

## sarama

[![Go Reference](https://pkg.go.dev/badge/github.com/Shopify/sarama.svg)](https://pkg.go.dev/github.com/Shopify/sarama)
[![Build Status](https://travis-ci.org/Shopify/sarama.svg?branch=master)](https://travis-ci.org/Shopify/sarama)
[![Coverage](https://codecov.io/gh/Shopify/sarama/branch/master/graph/badge.svg)](https://codecov.io/gh/Shopify/sarama)

Sarama is an MIT-licensed Go client library for [Apache Kafka](https://kafka.apache.org/) version 0.8 (and later).

### Getting started

- API documentation and examples are available via [pkg.go.dev](https://pkg.go.dev/github.com/Shopify/sarama).
- Mocks for testing are available in the [mocks](./mocks) subpackage.
- The [examples](./examples) directory contains more elaborate example applications.
- The [tools](./tools) directory contains command line tools that can be useful for testing, diagnostics, and instrumentation.

You might also want to look at the [Frequently Asked Questions](https://github.com/Shopify/sarama/wiki/Frequently-Asked-Questions).

### Compatibility and API stability

Sarama provides a "2 releases + 2 months" compatibility guarantee: we support
the two latest stable releases of Kafka and Go, and we provide a two month
grace period for older releases. This means we currently officially support
Go 1.15 through 1.16, and Kafka 2.6 through 2.8, although older releases are
still likely to work.

Sarama follows semantic versioning and provides API stability via the gopkg.in service.
You can import a version with a guaranteed stable API via http://gopkg.in/Shopify/sarama.v1.
A changelog is available [here](CHANGELOG.md).

### Contributing

- Get started by checking our [contribution guidelines](https://github.com/Shopify/sarama/blob/master/.github/CONTRIBUTING.md).
- Read the [Sarama wiki](https://github.com/Shopify/sarama/wiki) for more technical and design details.
- The [Kafka Protocol Specification](https://cwiki.apache.org/confluence/display/KAFKA/A+Guide+To+The+Kafka+Protocol) contains a wealth of useful information.
- For more general issues, there is [a google group](https://groups.google.com/forum/#!forum/kafka-clients) for Kafka client developers.
- If you have any questions, just ask!
