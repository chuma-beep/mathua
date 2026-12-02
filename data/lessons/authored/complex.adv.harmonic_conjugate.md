# Harmonic conjugates

A harmonic conjugate v pairs with a harmonic function u to form an analytic function u plus i v.

## Find the conjugate

Integrate the Cauchy-Riemann equations. The x derivative of v equals minus the y derivative of u. The y derivative of v equals the x derivative of u. The two integrations must agree up to a constant.

## Verify the Cauchy-Riemann equations

Differentiate the proposed pair. The two Cauchy-Riemann identities must hold at every point. A pair that satisfies them is analytic as a complex function.

## Check harmonicity

The Laplacian of u must be zero. A harmonic conjugate exists locally when u is harmonic. The conjugate is unique up to an additive constant.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (existence and uniqueness of a harmonic conjugate)

Let $u$ be harmonic on a simply connected domain $U$. Then there is a harmonic $v$ on $U$, unique up to an additive constant, with $u+iv$ analytic on $U$.

## Proof

Set $P=-u_y$ and $Q=u_x$. Then $P_y=-u_{yy}=u_{xx}=Q_x$ because $u$ is harmonic, so the $1$-form $P\,dx+Q\,dy$ is closed. On a simply connected domain every closed $1$-form is exact, so there is $v$ with $v_x=P=-u_y$ and $v_y=Q=u_x$. These are the Cauchy-Riemann equations for $u+iv$, which is therefore analytic; $v$ is harmonic as the imaginary part of an analytic function. Two such $v$ differ by a function with zero gradient on a connected set, hence by a constant.

## Worked example

Find a harmonic conjugate of $u=x^2-y^2$.

**Step 1.** $u_x=2x$ and $u_y=-2y$.

**Step 2.** Cauchy-Riemann requires $v_y=u_x=2x$, so integrating in $y$ gives $v=2xy+\phi(x)$.

**Step 3.** Also $v_x=-u_y=2y$, so differentiating $v$ gives $2y+\phi'(x)=2y$, hence $\phi'(x)=0$ and $\phi$ is constant.

**Answer.** $v=2xy+C$, and $u+iv=z^2+iC$ up to a constant, which is analytic.

**Check.** $v_{xx}=0$, $v_{yy}=0$, so $v$ is harmonic; and $u+iv$ with $C=0$ is exactly $z^2$, whose real part is $u$.

### Common mistake

Integration must use both equations, and the constant of integration may depend on the other variable. Taking $v_y=2x$ and writing $v=2xy$ without checking $v_x$ happens to work here but fails in general: for $u=x^2-y^2+2y$ the same first step gives $v=2xy+\phi(x)$, and the second equation forces $\phi'(x)=-2$, so $\phi=-2x+C$ and the true conjugate is $v=2xy-2x+C$; dropping the $x$-dependent term breaks Cauchy-Riemann.
