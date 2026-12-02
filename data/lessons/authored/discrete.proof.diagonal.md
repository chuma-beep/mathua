# Cantor's diagonal argument

Cantor's diagonal argument shows that the real numbers cannot be listed. Given any listing, a number is constructed to differ from the \(n\)-th entry at the \(n\)-th digit.

## Assuming a listing

Suppose every real in an interval appears in a sequence. Write each expansion as a digit string and arrange them in rows.

## The diagonal

Change the \(n\)-th digit of the \(n\)-th row, choosing a digit different from 9 to avoid the ambiguity of trailing nines. The resulting string is not any row.

## The contradiction

The constructed number differs from every listed number at one digit, so the listing was incomplete. No listing can exist.

To check your understanding, enumerate the rows, change the diagonal digit and compare with every row.

Diagonalisation is a general technique for proving that a set cannot be enumerated. It later reappears in the halting problem and in the time hierarchy theorem.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Cantor's diagonal argument)

The real numbers in $(0,1)$ cannot be listed. Given any function $f:\mathbb{N}\to(0,1)$, there is a real $x\in(0,1)$ with $x\neq f(n)$ for every $n$.

## Proof

Write each $f(n)$ as a decimal $0.d_{n1}d_{n2}d_{n3}\dots$, choosing the expansion that does not end in repeating nines. Define $x=0.e_1e_2e_3\dots$ by $e_n=1$ if $d_{nn}\neq1$ and $e_n=2$ if $d_{nn}=1$. Then $e_n\neq d_{nn}$ for every $n$, so $x$ differs from $f(n)$ in the $n$-th decimal place. Hence $x$ is not in the range of $f$, and no listing is surjective.

## Worked example

Let the list begin $0.5000\ldots$, $0.3141\ldots$, $0.9990\ldots$.

**Step 1.** Diagonal digits: $5$, $1$, $9$.

**Step 2.** Replace each: $5\to1$, $1\to1$, $9\to1$.

**Step 3.** The constructed number begins $0.111\ldots$, which differs from the first listed number at position 1, the second at position 2, and the third at position 3.

**Answer.** $0.111\ldots$ is not on that list, and the procedure works against any list.

**Check.** The construction avoids the $0.999\ldots=1.000\ldots$ ambiguity by fixing the digit set $\{1,2\}$.

### Common mistake

Applying the diagonal argument to the rationals in $(0,1)$ and concluding they are uncountable. The construction produces a real that is missing from a *given* list; it says nothing about whether a different listing could include it.
