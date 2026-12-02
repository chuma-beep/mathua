# The Jones polynomial

The Jones polynomial studies the Jones polynomial is a knot invariant defined by a skein relation. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Value at one

Value at one starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Skein exponent

Skein exponent carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Crossing change

Crossing change interprets the result and checks it against the definition. Compare with a second example and state what the answer means in the jones polynomial.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem.** The Jones polynomial $V_L(t)$ is an invariant of oriented links: if two link diagrams represent the same link, their Jones polynomials agree. It satisfies the skein relation

$$t^{-1}V_{L_+} - t\,V_{L_-} = (t^{1/2} - t^{-1/2})\,V_{L_0},$$

with $V_{\text{unknot}} = 1$, and it is determined by these data.

## Proof

Define $V_L$ via the Kauffman bracket $\langle D \rangle$, an invariant of framed unoriented diagrams regularised by the rules

$$\langle D \rangle = \langle D_+ \rangle + A^2\langle D_0 \rangle, \qquad \langle \bigcirc \rangle = 1,$$

and the Kauffman bracket of a diagram with $c$ crossings and $n$ circles being multiplied by $A^{-c}$ and adjusting by the writhe. The bracket is invariant under Reidemeister moves II and III, and under I it changes by a factor $A^{\pm 3}$; multiplying by the writhe factor $(-A^3)^{-w(D)}$ cancels that change, and a further substitution $A = t^{-1/4}$ gives $V_L(t)$.

Reidemeister's theorem states that two diagrams of the same link are related by finitely many moves I, II and III, possibly with planar isotopy. Since $V$ is unchanged by each move, it is unchanged by any sequence, hence is a link invariant. The skein relation is a direct computation on the three local diagrams in the definition of the bracket.

## Worked example

Compute $V$ of the trefoil using the skein relation and the known value for the Hopf link.

**Step 1.** For the Hopf link $H$ with linking number $1$, the bracket computation gives $V_H = -t^{-5/2} - t^{-1/2}$.

**Step 2.** Apply the skein relation to one crossing of the trefoil: the $L_+$ diagram is the trefoil, the $L_-$ is the unknot, and the $L_0$ is the Hopf link.

**Step 3.** Solve: $t^{-1}V_{3_1} - t \cdot 1 = (t^{1/2} - t^{-1/2})(-t^{-5/2} - t^{-1/2})$.

**Answer.** $V_{3_1}(t) = -t^{-4} + t^{-3} + t^{-1}$.

**Check.** $V_{3_1}(1) = -1 + 1 + 1 = 1$, matching the value at $t = 1$ for any knot, since the bracket with the substitution $A = 1$ counts with signs that cancel.

### Counterexample

The Jones polynomial does not determine the link. The two trefoils have different polynomials, $V$ detects chirality there, but there are distinct knots with equal Jones polynomials, for instance the Kinoshita-Terasaka and Conway knots, and there are non-trivial links with $V = 1$, such as certain links with trivial Jones polynomial found by Eliahou, Kauffman and Thistlethwaite. So $V$ is an invariant, not a complete one.
