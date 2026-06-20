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

## Run it locally

You need Go 1.26 or newer and Node 24. No Vercel account is needed.

```sh
npm ci
npm run dev
```

Open http://127.0.0.1:5173. The API listens on port 8080. If that port is taken,
use `API_PORT=8090 npm run dev`.

To call the API yourself while it is running:

```sh
curl -X POST http://127.0.0.1:8080/api/check \
  -H 'Content-Type: application/json' \
  -d '{"faculty":"engineering_cs","program":"software_engineering","year":"2","gpa":"5_5_to_6","residency":"domestic","enrolment":"full_time","optional":{"financial_need":true,"max_student_loans":true}}'
```

The allowed values are the `id` fields in `eligibility/questions.json`. Leave a
question out of `optional` to skip it. Unknown fields, unknown values and bodies
over 4096 bytes are rejected.

## Test it

```sh
npm run typecheck   # TypeScript
npm run build       # production build of the frontend
npm test            # Go tests and Jest tests
npm run test:e2e    # Cypress; starts the app itself, so stop `npm run dev` first
```

The first Cypress run needs the Cypress binary, which `npm ci` downloads.
`.github/workflows/ci.yml` runs all of the above on GitHub.

## Deploy to Vercel

1. Put this repository on GitHub.
2. In Vercel, choose **Add New**, then **Project**, and import the repository.
3. Keep the defaults. `vercel.json` already selects the Vite preset, and there
   are no environment variables to set. The root directory is the repository
   root.
4. Press **Deploy**.
5. Send the `curl` request above to `https://your-app.vercel.app/api/check` and
   check that you get the three groups back.
6. Add the live link and a screenshot to the top of this file.

Vercel builds the Go file in `api/` with its Go runtime, which Vercel labels
Beta. The Go version comes from `go.mod`.

## Add an award

Add an entry to the `awards` list in `eligibility/awards.json`. Copy facts only
from the award's official page, and leave a field empty (`""` or `[]`) if the
page does not say.

```json
{
  "id": "short-unique-name",
  "name": "Name as written on the page",
  "amount": "",
  "deadline": "",
  "documents": [],
  "url": "https://www.uvic.ca/...",
  "checkedOn": "2026-12-14",
  "rules": [],
  "checkYourself": [],
  "conditions": [],
  "preferences": []
}
```

- `rules` decide the group. Each has a `requirement` sentence that students see.
- `checkYourself` holds requirements a form cannot judge. Any entry here keeps
  the award out of "Likely eligible".
- `conditions` and `preferences` are shown on the card only.

There are three kinds of rule:

```json
{ "kind": "one_of", "field": "year", "values": ["3", "4"], "requirement": "..." }
{ "kind": "min_gpa", "minimum": 5.5, "requirement": "..." }
{ "kind": "yes", "question": "financial_need", "requirement": "..." }
```

`one_of` works on `faculty`, `program`, `year`, `residency` and `enrolment`.
`min_gpa` also accepts `"newStudentsExempt": true`, for rules that only bind
continuing students: a first year student with no GPA yet then passes.

If the award needs a program or a yes/no question that does not exist yet, add it
to `eligibility/questions.json`. The form picks it up with no code change.

Then run `npm test`. It fails on misspelled fields, unknown values and yes/no
questions that no award uses. A new *kind* of rule needs code in
`eligibility/rules.go` and tests for it.

General bursaries share the same conditions. Their document list comes from
UVic's [bursary programs page](https://www.uvic.ca/safa/bursaries/about/index.php).
