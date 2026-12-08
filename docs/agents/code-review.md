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

After a fix, agree on the follow-up review's scope with the user. Review the
fix and its affected behavior against the original finding and relevant
requirements; expand the scope if the fix or new evidence warrants it. State
the reviewed range and whether the original finding is resolved. An unresolved
blocking finding or a new blocking finding prevents a passing review; otherwise
report the outcome and leave discretionary improvements to the user's judgment.
