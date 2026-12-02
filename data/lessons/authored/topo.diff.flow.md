# Flows of vector fields

A vector field generates a flow, the one-parameter family of diffeomorphisms that moves each point along its integral curve. Linear fields make the flow explicit.

## The linear flow

For the field \(x' = kx\) on the line, the flow is \(x(t) = x_0 e^{kt}\). The multiplier after time \(t\) is \(e^{kt}\).

## Fixed points

A fixed point of the flow is a zero of the field. The field \(x' = x - x^2\) has fixed points at zero and one, so there are two.

## Divergence

The divergence of a field is the trace of its derivative. In two dimensions, \(\nabla \cdot F = \partial_x F_1 + \partial_y F_2\) measures the instantaneous expansion of area.

To check your understanding, exponentiate the rate, solve for the zeros and add the partial derivatives.

A flow is the integral curve written as a family of maps.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (flow box).** Let $F \colon U \to \mathbb{R}^n$ be $C^1$ on an open $U$ and let $x_0 \in U$. Then there is an interval $(-\varepsilon, \varepsilon)$ and a neighbourhood $V$ of $x_0$ such that the initial value problems $\dot{x} = F(x)$, $x(0) = p$ have unique solutions $\varphi_t(p)$ for $t \in (-\varepsilon, \varepsilon)$, and $\varphi_{s+t} = \varphi_s \circ \varphi_t$ wherever both sides are defined. If $F$ is merely continuous, uniqueness can fail.

## Proof

The map $\Phi(t, p) = p + \int_0^t F(\varphi_s(p))\, ds$ is a contraction on a small ball of continuous curves for small $t$, because $F$ is locally Lipschitz and the Lipschitz constant times $t$ is below one. Banach's fixed point theorem gives a unique local solution, continuous in the initial point by the same contraction estimate. Uniqueness lets solutions be concatenated, giving $\varphi_{s+t} = \varphi_s \circ \varphi_t$.

## Worked example

Take $F(x, y) = (-y, x)$ on $\mathbb{R}^2$ and $p = (1, 0)$.

**Step 1.** The candidate is $\varphi_t(p) = (\cos t, \sin t)$; differentiating gives $(-\sin t, \cos t) = F(\varphi_t(p))$.

**Step 2.** $\varphi_0(p) = (1,0) = p$, and $\varphi_s(\varphi_t(p)) = (\cos(s+t), \sin(s+t))$, so the group law holds exactly.

**Answer.** Every orbit is a circle of radius $|p|$ travelled at unit speed, and $\varphi_t$ is rotation by $t$.

**Check.** $|\varphi_t(p)|^2 = \cos^2 t + \sin^2 t = 1$ for all $t$, so the flow conserves the radius, as $\langle F(x), x \rangle = 0$ requires.

### Counterexample

The scalar equation $\dot{x} = \sqrt{|x|}$ with $x(0) = 0$ has $x(t) = 0$ and $x(t) = t^2/4$ as two distinct solutions for $t \ge 0$. Both satisfy the equation, and $\sqrt{|x|}$ is continuous but not Lipschitz at $0$. There is no well-defined flow: the map $t \mapsto \varphi_t(0)$ is not determined by the data, and uniqueness, which the theorem obtains from the Lipschitz condition, genuinely fails.
