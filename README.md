# SoftCheck

**Live link:** _add after the first deploy_

**Screenshot:** _add after the first deploy_

SoftCheck is an unofficial web app for University of Victoria undergraduates. You
answer a few questions and it shows which of 15 scholarships and bursaries you
might be eligible for, so you can tell which ones are worth reading about before
you apply.

It is not affiliated with UVic. The results are estimates. UVic decides who gets
an award, and the official page for each one is what counts.

## What it does

You pick your faculty, program, year, GPA range, domestic or international, and
full-time or part-time. There are also yes/no questions you can skip. Each award
then lands in one of three groups:

- **Likely eligible:** your answers meet every rule SoftCheck can check.
- **Not eligible:** at least one rule fails. The card says which.
- **Check yourself:** nothing rules you out, but you skipped a question that
  matters, or the award has a requirement a form cannot judge.

Cards also list the documents, the deadline, a link to the official page, and
"Also required" conditions such as minimum course units. Those conditions are
shown for you to read. They do not change which group an award is in.

SoftCheck does not ask for your name, student number or email, and its code does
not save or log your answers.

## Limits

- It covers 15 awards. UVic has many more: search
  [scholarships](https://webfilters.uvic.ca/scholarships) and
  [bursaries](https://webfilters.uvic.ca/bursaries).
- Award details were read from uvic.ca on 2026-12-14. They can change.
- Requirement text is paraphrased in plain language.
- It is for undergraduates. Law and graduate programs are not listed.

## How it works

```
 Browser: React form (src/)
        |
        |  POST /api/check   {faculty, program, year, gpa, ...}
        v
 api/check.go              checks size and format of the request
        |
        v
 eligibility/              checks answers, applies the rules
   awards.json             embedded in the Go program
   questions.json          embedded in the Go program, and also
        |                  imported by the form at build time
        v
 {"likely": [...], "check": [...], "notEligible": [...]}
```

There is no database. On Vercel, `api/check.go` runs as a serverless function.
On your computer, `cmd/devserver` runs the same handler.
