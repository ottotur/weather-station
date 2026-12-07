# Code review

Report Standards and Spec findings separately. Within each axis, distinguish:

- **Before PR:** concrete correctness, security, specification or documented
  standards issues that need resolution before the change is proposed.
- **Discretionary:** maintainability improvements and other judgment calls
  that do not block the PR; explain their impact.

After a fix, agree on the follow-up review's scope with the user. Review the
fix and its affected behavior against the original finding and relevant
requirements; expand the scope if the fix or new evidence warrants it. State
the reviewed range and whether the original finding is resolved. An unresolved
blocking finding or a new blocking finding prevents a passing review; otherwise
report the outcome and leave discretionary improvements to the user's judgment.
