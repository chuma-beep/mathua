# Concentration inequalities

Concentration inequalities bound how far an average deviates from its mean. Hoeffding needs bounded variables, and Bernstein adds a variance term.

## Hoeffding

The exponent is \(-2n\epsilon^2/(b-a)^2\) for variables in an interval of width \(b-a\). More samples shrink the deviation exponentially.

## Chernoff

The multiplicative form bounds a sum relative to its mean. It is sharper than Hoeffding for small deviations.

## Union bounds

A union over \(k\) events multiplies the failure probability by \(k\). The extra \(\log k\) appears in every sample complexity bound.

To check your understanding, set the interval width, use the multiplicative form and count the events.

Concentration turns an average into a guarantee.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Hoeffding's inequality bounds deviations of a mean)

For independent $X_i\in[a,b]$ with mean $\mu$,
$$P\bigl(|\bar X-\mu|\ge t\bigr)\le2\exp\Bigl(-\frac{2nt^2}{(b-a)^2}\Bigr).$$

## Proof

The proof uses the Chernoff method: for any $\lambda>0$, Markov's inequality gives $P(\bar X-\mu\ge t)\le e^{-\lambda t}\prod_iE[e^{\lambda(X_i-\mu)/n}]$. Hoeffding's lemma bounds each moment generating factor by $e^{\lambda^2(b-a)^2/(8n^2)}$, and optimising over $\lambda$ gives $\exp(-2nt^2/(b-a)^2)$. The two-sided bound follows by applying the one-sided result to both signs.

## Worked example

**Step 1.** $n=100$, $X_i\in[0,1]$, $t=0.1$.
**Step 2.** The exponent is $-2(100)(0.01)=-2$.
**Step 3.** The bound is $2e^{-2}=0.2707$.

**Answer.** deviation probability at most $0.271$.

**Check.** For $t=0.05$ the exponent becomes $-0.5$ and the bound $1.213$, which is vacuous, showing the bound is loose for small samples.

### Common mistake

using Hoeffding for variables with unbounded range; the bound requires a finite range and gives nothing otherwise.
