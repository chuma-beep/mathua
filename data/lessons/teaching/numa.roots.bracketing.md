# Bracketing versus Open Methods

**Bracketing versus open methods:** bracketing methods keep a sign change and are guaranteed to converge, while open methods use one or two guesses and can converge faster but may diverge.

## The two families

A bracketing method needs two points where the function has opposite signs, which guarantees a root between them by continuity, and it never loses that guarantee. An open method needs only starting guesses and follows a formula, so it can move anywhere. The bracket is a promise; the open method is a gamble that usually pays.

## Worked: a failure of the open method

Newton's method fails when the derivative at a guess is zero, because the step becomes infinite. It can also jump far from the root when the tangent line is nearly horizontal. A bracketing method applied to the same problem would simply keep halving a valid interval and would still arrive, more slowly but surely.

## Choosing a method

In practice one often starts with a bracket to locate a root roughly and then switches to an open method to polish it quickly. The bracket supplies the guarantee and the starting guess; the open method supplies the speed. Hybrid methods formalise this by falling back to bisection whenever a Newton or secant step would leave the bracket.

## Theorem (a sign change brackets a root)

If $f$ is continuous on $[a,b]$ and $f(a)f(b)<0$, then $f$ has at least one zero in $(a,b)$; for a monotone $f$ that zero is unique.

## Proof

The intermediate value theorem gives the zero from the sign change, since a continuous image of a connected interval is connected and must contain 0. If $f$ is strictly monotone the value 0 is attained at most once, so the zero is unique and the bracket can be shrunk to any accuracy.

## Worked example

Bracket a root of $f(x)=x^3-x-2$.
**Step 1.** $f(1)=1-1-2=-2<0$.
**Step 2.** $f(2)=8-2-2=4>0$.
**Step 3.** $f'(x)=3x^2-1>0$ on $[1,2]$, so the root there is unique.

**Answer.** a unique root in $(1,2)$.

**Check.** $f(1.5)=3.375-1.5-2=-0.125$, so the root lies in $(1.5,2)$ and is close to 1.5.

### Common mistake

Accepting a sign change without checking continuity, or claiming uniqueness when the function wiggles.
