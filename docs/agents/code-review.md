# Code review

Report Standards and Spec findings separately. Within each axis, distinguish:

- **Before PR:** concrete correctness, security, specification or documented
  standards issues that need resolution before the change is proposed.
- **Discretionary:** maintainability improvements and other judgment calls
  that do not block the PR; explain their impact.

For each changed behavioral scenario and each task marked complete, trace its
acceptance criteria to concrete tests or other verification evidence. Check
that assertions distinguish the specified values, missing values, source
identity and failure behavior where applicable; an element's presence or a
passing test count alone does not establish those outcomes. Report missing or
insufficient evidence as a Spec finding and cite the requirement and test.

## Blocking findings loop

Unless the user requests a review without changes, resolve all Before PR
findings without waiting for a separate fix request:

1. Tell the user what will be fixed and why, then fix the findings and run
   applicable tests.
2. Review the fix and its affected behavior against the original findings and
   relevant requirements. State the reviewed range and whether each original
   finding is resolved; expand the scope if the fix or new evidence warrants it.
3. If any blocking finding remains or a new one appears, repeat the loop.
   Stop and ask the user when a fix requires a product or architecture decision
   outside the agreed scope, or when progress is blocked.
4. Once no blocking findings remain, run applicable final checks. Report their
   results, including failures and checks not run. Do not claim a passing review
   while a blocking finding or required check remains unresolved.

Present all discretionary findings together at the end, with their impact and
recommendations. Leave their implementation to the user's decision.
