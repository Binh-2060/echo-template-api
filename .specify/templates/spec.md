# Spec: <feature name>

<!--
What to build and why. No Go code, SQL, table names or file names: those go in plan.md.
Replace every <...>, delete these comments, and write "None" in a section that does not apply.
Do not guess. Put anything unclear under "Open questions" (R00).
-->

- **Status:** Draft <!-- Draft -> Approved -> Done. Only the maintainer approves. -->
- **Branch:** `<type>/<short-name>`
- **Date:** <YYYY-MM-DD>

## Goal

<One to three sentences: the problem, who has it, and what is better when this is done.>

## Scope

**Included**

- <what this change does>

**Not included**

- <what a reader could expect, but this change does not do>

## User stories

<!-- Most important first. Each story must be useful and testable alone. -->

- **US1:** As a <role>, I want <action>, so that <benefit>.

## Business rules

<!-- One rule per line, exact enough to test: "at most 100 characters", not "a valid length". -->

- **BR1:** <rule>

## API contract

<!-- What the client sees. Repeat for each endpoint. Describe only respData: httpx adds the rest. -->

### `<METHOD> /api/v1/<path>`

**Access:** <public, any signed-in user, only the owner, or a role>

**Request**

| Field     | Type     | Required | Rule                  |
| --------- | -------- | -------- | --------------------- |
| `<field>` | <string> | <yes>    | <1 to 100 characters> |

**Responses**

| HTTP status | `respCode` | When              | `respData` |
| ----------- | ---------- | ----------------- | ---------- |
| <201>       | `00`       | <success>         | <fields>   |
| <400>       | `01`       | <invalid request> | `null`     |

## Acceptance criteria

<!--
How we check that it is done. Each one becomes at least one test. Cover the normal case, invalid
input and limits, each expected error, and missing permission.
-->

- **AC1** (US1, BR1): Given <starting state>, when <action>, then <result the client can see>.

## Sensitive data

<Personal or secret fields, and who may see them. They must never be logged (R02, R03).>

## Open questions

<!-- Must be empty before the status becomes Approved. Move each answer to the section it changes. -->

- [ ] **Q1:** <what is not clear>. Options: (a) <...>, (b) <...>. Recommended: <...>, because <...>.
