# Mathua open-core architecture

Status: assessment and proposed direction. No repository was created, migrated
or relicensed. No code was moved.

## Existing licence position

Mathua's source is MIT licensed. The MIT grant on code already distributed
cannot be revoked by moving that code to a private repository. A recipient of
the existing code keeps the rights the licence granted. The same is true of
third-party dependencies and content: their licences travel with them.

The following are not affected by a Plus decision:

- `LICENSE` and existing copyright notices.
- Algebrica and OpenStax content licences.
- ORCCA attribution.
- npm and Go dependency licences.
- The public repository's commit history.

Any future proprietary work must be new code with clear ownership, or code
whose licence permits proprietary distribution. It cannot be existing MIT code
made private by copying it.

## Component classification

| Component | Current licence | Ownership | Can remain open | New work can be proprietary | Legal review |
|---|---|---|---|---|---|
| Next.js frontend shell, routes, theme | MIT | Mathua | yes | new premium screens, carefully | no for existing |
| Go API, auth, storage, migrations | MIT | Mathua | yes | new billing and entitlement adapters | no for existing |
| Learning engine, mastery, review, scheduler | MIT | Mathua | yes | no, this is the free loop | no |
| Curriculum, concept DAG, lesson loader | MIT code; content separately licensed | Mathua code; third-party content | yes | no, keep public | yes for content |
| Lesson prose and diagrams | Algebrica CC BY-NC 4.0, OpenStax CC BY-NC-SA 4.0, ORCCA CC BY 4.0 | third parties | yes | no, do not move | yes |
| Reasoning Lab catalogue and grading | MIT | Mathua | yes | possible for future advanced exercises | editorial review |
| Course Mapper extraction and mapping | MIT | Mathua | yes | possible for future models or hosted service | no for current code |
| Readiness and Retention | MIT | Mathua | yes | possible for future reports | no for current code |
| Billing and entitlements | MIT | Mathua | yes | adapter secrets and operations are private | provider review |
| Contributor registry | MIT | Mathua | yes | no, trust and safety should be auditable | privacy review |
| Analytics | MIT | Mathua | yes | queries and dashboards can be private | privacy review |
| Internal administration | MIT | Mathua | yes | no, keep auditable | no |
| Footer and brand assets | MIT for code; images removed | Mathua | yes | brand assets may be private | yes for new art |

## Proposed boundary

Public repository, MIT:

- The free learning application.
- Core API, auth, storage, migrations.
- Concept and prerequisite systems.
- Mastery, review, scheduling and XP.
- Course Mapper extraction and mapping as currently implemented.
- Reasoning Lab catalogue and grading as currently implemented.
- Contributor registry and admin API.
- Public documentation and developer tooling.

Potential private repository or private service, only for new work:

- A hosted premium reporting service with proprietary models.
- Future advanced Reasoning Lab content or grading that is not needed by the
  free loop.
- Commercial billing adapters and operational credentials.
- Commercial analytics queries and dashboards.
- Enterprise or institutional integrations.

Do not move the current implementations merely to make Plus look proprietary.
They already work, they are tested and they are part of the public trust story.
The commercial value is the hosted product, the support, the content pipeline
and future work, not the secrecy of a lexical mapper.

## Integration options

### Option A: one public repository, hosted Plus

Recommended for now. The public code contains everything needed to self-host
the free loop and a basic Plus. The hosted service adds operations, support and
future private modules. No network boundary is needed.

Advantages: simplest, no duplicated API, no new infrastructure cost, keeps the
existing deployment and SQLite/Postgres parity.

Risk: a competitor can self-host the current Plus capabilities. That is
acceptable while the moat is the hosted experience and new work, not the
current code.

### Option B: public core plus private premium service

Use only if a future capability must remain secret. The public Go API calls a
private service over authenticated server-to-server HTTP with a documented
contract. The browser never receives the proprietary algorithm. The private
service must not become a second source of learner identity or entitlement.

This adds a deployment, a secret, a network hop, a failure mode and a second
database decision. It is not justified by the current three capabilities.

### Option C: private monorepo

Not recommended during the current work. Moving existing MIT code would not
make it proprietary, and it would break the public build and contributor
workflow. It also complicates the licence audit.

## Shared contracts if Option B is used

- `POST /internal/plus/...` with a service token and a bounded timeout.
- The public API remains the only client-facing boundary.
- The private service returns a result, not an entitlement decision.
- Entitlements stay in `internal/entitlements`, in the public API.
- No learner document is sent without a documented purpose, retention and
  deletion path.
- A private service outage must degrade to an honest unavailable message, not
  to an invented result.

## Deployment

Current: one Go binary, Next.js, SQLite for development and Postgres for
multi-user. Keep that. A private service would add a container and a secret,
not a microservice fleet.

## Developer workflow

- Public contributors use the public repository and the existing MIT terms.
- Private contributors need a contributor agreement, repository access,
  secret-handling rules and offboarding.
- A change that touches both sides needs a contract test in the public repo.
- Do not put private keys or commercial data in the public repository.
- Keep the public build runnable without private services for the free loop.

## IP and contributor terms

A GitHub pull request does not automatically assign copyright. The existing MIT
contributions remain under MIT. A future contributor agreement should address:

- Copyright licence or assignment for new contributions.
- Patent grant.
- Right to use the contribution in a hosted or proprietary service.
- Confidentiality for private repository access.
- Third-party contribution rights.
- Offboarding and access removal.

This is a counsel-ready list, not legal advice. No contributor terms were
changed in this work package.

## Migration risks

- Rewriting history or moving code can break the MIT grant narrative.
- Removing licence notices is a licence breach.
- Moving third-party content into a private repository may breach its licence.
- A private fork of public code does not become proprietary.
- A split repository can drift and break build reproducibility.
- A private service adds cost and a new outage surface.

## Recommended sequence

1. Keep the current public repository and MIT licence.
2. Launch the hosted product only after legal, provider and price approval.
3. Add private work as new modules or a new service, not by moving existing
   code.
4. Record the boundary and the ownership of every new private module.
5. Revisit a repository split only with explicit owner approval and a licence
   review.
