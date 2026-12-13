# Import a pull request

1. Read `gh pr view <number> -R <owner/repo> --json state,isDraft,baseRefName,baseRefOid,headRefOid`. Import a draft or closed-unmerged PR only when the user requested that state. For a merged PR, identify the landed commits on the tracked upstream instead.
2. Fetch both endpoints with `git fetch --no-tags -- <upstream-url> refs/pull/<number>/head refs/heads/<baseRefName>`. Check that the first two SHAs in the file named by `git rev-parse --git-path FETCH_HEAD` match `headRefOid` and `baseRefOid`, respectively. If either changed, refresh the PR metadata and fetch again. Keep the two verified full SHAs for the entire import. Preparation replaces `FETCH_HEAD`.
3. Follow [replay steps 1–2](../SKILL.md#replay-upstream) with branch `fork/replay-pr-<number>`. Keep the configured upstream branch for the local record, even when the PR targets another branch.
4. Follow replay steps 3–7 with these commands throughout, including conflict recovery and the final pending check. Use the **base SHA first**, then the head SHA.

   ```sh
   upstream pending --pr <base-sha> <head-sha>
   upstream mark --pr <base-sha> <head-sha> <commit> <skipped|ported> <reason>
   upstream apply --pr <base-sha> <head-sha> [<commit> ...]
   ```

   The range excludes commits already on the PR's base branch. Existing path rules still apply. New path rules affect future replays too, so use a commit decision for a PR-specific exception. After an abort, port the conflicting commit and rerun the same scoped apply command. Earlier picks remain in place.

For upstream test comparisons use the pinned PR head. Leave unrelated upstream commits pending. When the PR lands, normal replay recognises the original SHAs or equivalent patches. Review any pending squash commit against the imported changes.
