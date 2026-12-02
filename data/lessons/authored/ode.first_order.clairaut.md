# Clairaut equations

A Clairaut equation has the form y equals x y prime plus f of y prime. Differentiating once turns it into a relation between y prime and x.

## Differentiate the Clairaut form

Differentiate y equals x p plus f of p with respect to x, where p is y prime. The terms x p and p cancel after the product rule. The result factors as x plus f prime of p times p prime equals zero.

## Find the general solution

The factor p prime equals zero gives p equal to a constant c. Substituting back gives the family y equals c x plus f of c. This is the general solution, one line for each choice of c.

## Verify the singular solution

The other factor x plus f prime of p equals zero gives the envelope. Eliminating p between that relation and the original equation gives the singular solution. Differentiating the envelope recovers the original equation.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (general and singular solutions of Clairaut's equation)

For $y=xy'+f(y')$ with $f\in C^1$, every line $y=cx+f(c)$ is a solution, and differentiating gives $\bigl(x+f'(p)\bigr)p'=0$ where $p=y'$. Hence either $p=c$ (the lines) or $p$ solves $x+f'(p)=0$, whose solution is a further, usually singular, solution.

## Proof

Let $p=y'$. Differentiating $y=xp+f(p)$ in $x$ gives $p=p+xp'+f'(p)p'$, so $p'\bigl(x+f'(p)\bigr)=0$. Where $p'=0$, $p$ is constant and the equation reduces to $y=cx+f(c)$. Where $x+f'(p)=0$, the pair $(x,y)$ traces a curve parametrised by $p$: $x=-f'(p)$ and $y=-pf'(p)+f(p)$. Any point of that curve where it meets a line family tangentially is an envelope, which is why it is a solution not obtained by choosing $c$.

## Worked example

Solve $y=xy'+(y')^2$.

**Step 1.** With $f(p)=p^2$, the lines are $y=cx+c^2$.

**Step 2.** The singular branch needs $x+2p=0$, so $p=-x/2$.

**Step 3.** Then $y=-p\cdot 2p+p^2=-p^2=-\frac{x^2}{4}$.

**Answer.** $y=cx+c^2$ for every $c$, plus the envelope $y=-\frac{x^2}{4}$.

**Check.** For the envelope, $y'=-\frac{x}{2}$ and $xy'+(y')^2=-\frac{x^2}{2}+\frac{x^2}{4}=-\frac{x^2}{4}=y$.

### Common mistake

Presenting the singular solution as a member of the one-parameter family. It is not: no choice of $c$ produces the envelope, which is tangent to every line of the family.
