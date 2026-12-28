# Focused product direction

## Working identity

RepoPilot is a working repository name. Other public projects already use it. Choose and check a distinct public product name before launch. The product's first job is **trace a developer-visible action to the code that handles it and changes state**, with clickable source evidence.

## First user and question

A developer joining an Odoo project asks: “When I click this button, what code runs and what business state changes?” The first supported trace starts from an Odoo XML button and follows its declared model method into Python source. A trace is a sequence of evidence-backed steps, not a generated architecture overview.

Example target: **Set to Draft → `purchase.order` → `button_draft()` → the line that writes the draft state**. This is an acceptance scenario to verify against a selected Odoo commit. It is not a claim that every Odoo version implements that path identically.

## MVP scope

1. Import a public Odoo repository at an identified commit, or analyze a local checkout. Allow a specific addon/subfolder to keep work bounded.
2. Index Odoo XML view buttons: visible label, `name`, `type`, model/view context, file and line.
3. Index Python model declarations, `_name` / `_inherit`, methods, and literal state writes using static parsing.
4. Resolve a `type="object"` button to a model method only when evidence supports the match. Show unresolved or ambiguous steps clearly.
5. Present one compact trace with source previews and line references, plus a short onboarding explanation generated from the same trace.
6. Verify the path against a pinned Odoo version and original small fixtures. Never infer a verified runtime path from a button label alone.

## First release gate

- A developer can search for a visible Odoo button label and receive at least one verified end-to-end trace to a state mutation on a pinned Odoo commit.
- Every step has file and line evidence, and ambiguous matches are labeled.
- A scoped addon analysis completes within documented limits without executing repository code.
- A test changes the fixture's button, model or method and demonstrates that a stale trace is not shown.
- The UI remains readable on a large repository; it does not try to render the complete graph.

## Deliberately later

Laravel: route/action → controller → service/model write. React: button handler → request → server endpoint. NestJS: route decorator → controller → service/repository. General architecture maps, broad language coverage, AI chat, and multi-service infrastructure are not gates for the first Odoo trace. The existing parser and graph remain useful foundations, but should serve the trace workflow.

## Naming and differentiation

The working name overlaps with other GitHub repositories. GitDiagram already offers interactive repository architecture diagrams. The differentiator to validate is a concrete UI/API-to-business-logic trace with source evidence, especially for Odoo onboarding. Do not claim a unique name or market position until a public name and competitor review are completed.
