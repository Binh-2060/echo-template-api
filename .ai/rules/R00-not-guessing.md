# R00: Do not guess

If a task or the code is not clear, ask the maintainer before doing the work. Asking is always
welcome; a wrong guess costs more than a question.

## Before starting

1. Read the task, the related code and `.specify/memory/architecture.md`. Do not ask what they
   already answer.
2. Make sure you can say what must change, why, and how to check that it is done.
3. If you cannot, stop and ask.

## Ask when

- The goal or the expected result is missing or can be read in more than one way.
- The task conflicts with the code, the documents or another rule.
- A business rule, API contract, database schema or security decision is not written down.
- The change would delete data, break existing clients or go beyond the task.

Small choices that are easy to undo, such as a local variable name, do not need a question. Follow
the existing code.

## How to ask

Send all questions together. For each one, say:

- what you found, with the file or document
- what is not clear
- the options, and which one you recommend

Example:

> `POST /orders` has no rule for an item that is out of stock. Should it (a) reject the whole
> order, or (b) accept it without that item? I recommend (a), because it is simpler for clients.

Wait for the answer before doing the part that depends on it. Other parts can continue.

## Never

- Invent requirements, API fields, table columns, settings or library functions. Check that they
  exist.
- Hide an assumption. If you made one, write it in your summary or pull request.
- Say that something works without testing it. If you could not test it, say so.

## When the task becomes clear

Repeat the agreed goal in one or two sentences, then start. If the answer changes a lasting rule or
design, update the document in the same change.