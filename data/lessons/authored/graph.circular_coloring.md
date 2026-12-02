# Circular coloring

Circular colouring replaces the discrete palette by a circle of circumference \(k\), with adjacent vertices required to be far apart.

## The definition

A \((k,d)\)-colouring maps the vertices to points of a circle of circumference \(k\) so that adjacent vertices are at circular distance at least \(d\). The circular chromatic number \(\chi_c(G)\) is the infimum of \(k/d\) over such colourings.

## Chromatic interpolation

Every graph satisfies \(\chi(G)-1<\chi_c(G)\le\chi(G)\). The circular chromatic number therefore refines the ordinary one, and integer values occur exactly when the two agree.

## Cycles

An even cycle has \(\chi_c=2\). An odd cycle \(C_{2k+1}\) has \(\chi_c=2+1/k\), so \(C_5\) has \(5/2\) and \(C_7\) has \(7/3\). These are the standard examples of non-integer circular chromatic numbers.

To check your understanding, place the vertices on a circle, compare with the chromatic number and handle an even cycle.

A circle with a minimum gap interpolates between the integer chromatic numbers.

## Theorem (circular chromatic number)

A $(k,d)$-colouring maps $V$ to $\mathbb Z_k$ so that adjacent vertices differ by at least $d$ modulo $k$. The circular chromatic number is $\chi_c(G)=\inf\{k/d\}$, and $\chi(G)-1<\chi_c(G)\le\chi(G)$.

## Proof

A $(k,1)$-colouring is a proper $k$-colouring, so $\chi_c\le\chi$. For the lower bound, a $(k,d)$-colouring with $k/d\le\chi-1$ would give a proper colouring with $\lfloor k/d\rfloor\le\chi-1$ colours after rescaling the circle, contradicting the definition of $\chi$. Hence the infimum lies in the stated interval.

## Worked example

Compute $\chi_c(C_5)$.

**Step 1.** With $k=5$, $d=2$, label the cycle $0,2,4,1,3$ around the five vertices; consecutive differences are $2$ or $-2\equiv3$, both at least 2.

**Step 2.** So $\chi_c(C_5)\le5/2$.

**Step 3.** A $(k,d)$-colouring of an odd cycle must take steps of size at least $d$ around a circle of circumference $k$ and return to its start after an odd number of steps, which forces $k/d\ge5/2$.

**Answer.** $\chi_c(C_5)=5/2$, while $\chi(C_5)=3$.

**Check.** At $k=5$, $d=2$ the ratio is $2.5$; any $d\ge3$ would need $k\ge8$ for the odd return, giving a larger ratio.

### Common mistake

Assuming $\chi_c=\chi$ always; the circular number can be strictly between $\chi-1$ and $\chi$, as $C_5$ shows.
