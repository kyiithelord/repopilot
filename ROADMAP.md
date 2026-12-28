# Focused roadmap

The current priority is the Odoo developer onboarding trace in [docs/PRODUCT_PIVOT.md](docs/PRODUCT_PIVOT.md).

1. **Trace contract and fixture:** define evidence, ambiguity and a small original Odoo-style button/model/state fixture.
2. **Odoo extractor:** XML button → model method → literal state mutation on a pinned Odoo commit.
3. **Trace UI:** search by action label, show a short step-by-step path and clickable source lines. Keep large-repository work scoped to an addon.
4. **Validation:** verify the Set to Draft scenario against a selected Odoo version, test ambiguous and missing links, document limits.
5. **Later adapters:** Laravel, React and NestJS after the Odoo workflow works.

Repository-wide diagrams, AI chat, PostgreSQL/Redis workers and broad framework coverage are deferred. The existing generic analyzer is a foundation, not the release goal. RepoPilot remains a working name until a distinct public name is chosen.
