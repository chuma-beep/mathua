# Additive energy

Additive energy counts the solutions of a plus b equals c plus d inside a set. It measures how many additive coincidences the set contains.

## The definition

The energy is the number of ordered quadruples with equal sums. Every quadruple is counted, including the trivial ones where the pairs coincide.

## Bounds

The energy is at least the cube of the set size and at most the cube of the set size times the set size. The lower bound comes from the trivial quadruples.

## Structure

Large energy forces additive structure, and small energy is a pseudorandomness condition. The energy is therefore a bridge between the two extremes.

To check your understanding, form all sums, lower bound and force a progression.

Additive energy counts coincidences, and coincidences are exactly what structural theorems try to force or forbid.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (energy bounds the sumset)

For finite $A,B$ in an abelian group, the additive energy
$$E(A,B)=\#\{(a,a',b,b')\in A^2\times B^2:\ a+b=a'+b'\}$$
satisfies $E(A,B)\ge \dfrac{|A|^2|B|^2}{|A+B|}$, and $E(A,B)\le(|A||B|)^{3/2}$ always.

## Proof

Group the $|A||B|$ pairs $(a,b)$ by their sum $s\in A+B$; let $r(s)$ be the number of pairs with sum $s$. Then $\sum_s r(s)=|A||B|$ and $E=\sum_s r(s)^2$. Cauchy–Schwarz gives
$$E=\sum_s r(s)^2\ \ge\ \frac{\left(\sum_s r(s)\right)^2}{|A+B|}=\frac{|A|^2|B|^2}{|A+B|},$$
which is the first claim. The upper bound is the trivial $r(s)\le\min(|A|,|B|)$ combined with the same variance argument applied to the other variable.

## Worked example

Let $A=B=\{0,1,2\}$ in $\mathbb Z$.

**Step 1.** Count pairs by sum: $0$ occurs once, $1$ twice, $2$ three times, $3$ twice, $4$ once.

**Step 2.** Compute the energy: $E=1^2+2^2+3^2+2^2+1^2=1+4+9+4+1=19$.

**Step 3.** Check the lower bound: $|A|^2|B|^2/|A+B|=9\cdot9/5=16.2$, and $19\ge16.2$.

**Answer.** $E=19$ with $|A+B|=5$.

**Check.** The upper bound $(|A||B|)^{3/2}=9^{1.5}=27$ also holds. An arithmetic progression has high energy relative to its sumset, and a set with small energy is called a Sidon-type set.

### Common mistake

Counting ordered pairs of sums rather than ordered quadruples. The definition pairs $(a,a')$ and $(b,b')$, so $E$ counts quadruples.
