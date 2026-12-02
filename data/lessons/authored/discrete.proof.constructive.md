# Constructive proofs

A constructive proof of an existential statement exhibits the object it claims exists. The witness may come with an algorithm, which makes the proof computationally useful.

## Witnesses

To prove \(\exists x\,P(x)\), produce a specific \(x\) and verify \(P(x)\). The verification is part of the proof and cannot be omitted.

## Algorithms as witnesses

A procedure that computes the object for every admissible input is a constructive proof of existence. Its termination and correctness are the verification.

## Constructive logic

Some schools of mathematics accept only constructive existence. In that setting a proof by contradiction of a negated universal is not enough.

To check your understanding, exhibit the object, describe the procedure and contrast with contradiction.

Constructive existence is stronger than nonconstructive existence because it carries the object. In ordinary mathematics both are accepted, but the constructive version gives more information.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (constructive existence)

If a statement has the form $\exists x\,P(x)$, a constructive proof exhibits a specific $x$ together with a verification that $P(x)$ holds. Existence proved this way also supplies an algorithm for finding the object.

## Proof

Take the particular value $x_0$ and check $P(x_0)$ directly. Because the check is a finite verification of the defining property, the existential claim follows by the introduction rule for $\exists$. No appeal to contradiction or to the excluded middle is needed, so the same argument yields a witness the reader can compute.

## Worked example

Find integers $a,b$ with $3a+5b=1$.

**Step 1.** Notice $5-3=2$, so $3\cdot 2+5\cdot(-1)=1$.

**Step 2.** Take $a=2$, $b=-1$.

**Check.** $3(2)+5(-1)=6-5=1$. The witness is explicit, and the same trick generalises: since $\gcd(3,5)=1$ the equation is always solvable, but here we did not merely assert it.

### Common mistake

Proving that a solution must exist without producing one, and calling that constructive. "By the Euclidean algorithm some pair exists" states existence; only an exhibited pair plus a check is constructive.
