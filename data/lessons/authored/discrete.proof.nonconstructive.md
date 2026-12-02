# Nonconstructive proofs

A nonconstructive proof establishes that an object exists without producing it. Counting arguments and contradiction are the usual routes.

## Counting

If more objects have a property than fail it, one with the property must exist. The proof never names that object.

## Contradiction

Assuming no object exists leads to a contradiction. The argument proves existence but gives no witness.

## The cost

A nonconstructive proof cannot be run. It may still establish a bound or decide a question that a constructive search could not.

To check your understanding, count both classes, assume nonexistence and note the missing witness.

Nonconstructive existence is a valid mathematical result with no algorithm attached. The distinction matters when the object is meant to be computed rather than merely known to exist.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (non-constructive existence)

A statement $\exists x\,P(x)$ can be proved without producing $x$, for instance by showing that failing to have such an $x$ is impossible.

## Proof

Two standard routes: (i) show $\neg\exists x\,P(x)$ leads to a contradiction, then invoke the equivalence $\neg\neg\exists x\,P(x)\to\exists x\,P(x)$ in classical logic; (ii) count a finite set and show more objects than slots, which forces at least one slot to hold two objects without identifying which.

## Worked example

Show that among any $367$ people two share a birthday.

**Step 1.** There are $366$ possible birthdays in a leap year.

**Step 2.** Assigning $367$ people to $366$ dates means some date receives at least $\lceil 367/366\rceil=2$ people.

**Answer.** Two people share a birthday, although the argument names none of them.

**Check.** With $366$ people the conclusion can fail, so the bound is exact.

### Common mistake

Presenting a counting argument and then claiming it identifies the pair. The pigeonhole principle proves existence only; finding the pair needs additional information.
