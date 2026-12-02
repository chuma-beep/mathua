# Euler's Homogeneous Function Theorem

**Homogeneous function:** one whose value at a scaled input is the scale raised to a power times the value; Euler's theorem ties its partial derivatives to the function itself.

## Homogeneity and its degree

A function of several variables is homogeneous of degree k when scaling every input by a factor scales the value by that factor raised to k. Polynomials whose every term has the same total degree are homogeneous of that degree, and the reciprocal of a distance-like expression is homogeneous of a negative degree. Homogeneity captures the idea that the function has no preferred length scale, so its values depend on direction and overall size but not on absolute position.

## Euler's identity

Euler's theorem says that for a differentiable homogeneous function, the sum of each input times the partial derivative in that input equals the degree times the function. It is obtained by differentiating the scaling identity with respect to the scale and then setting the scale to one. Differentiating repeatedly gives further identities for the higher partial derivatives, and the theorem is the multidimensional form of the one-variable statement that a power function satisfies input times its derivative equals the exponent times the function.

## Using the identity

Euler's identity computes the weighted sum of the partial derivatives from the value of the function alone, without finding the derivatives first, which is its practical advantage. In economics a production function homogeneous of degree one has total output equal to the sum of the payments to each input at its marginal product, the statement that the distribution of output exhausts the product. The identity also gives quick consistency checks on computed gradients and gradients of power-law functions.

## Theorem (Euler's theorem on homogeneous functions)

Let $f : U \to \mathbb{R}$ be differentiable on an open set $U \subseteq \mathbb{R}^n$ that is star-shaped about the origin, and suppose $f$ is positively homogeneous of degree $k$, that is $f(tx) = t^k f(x)$ for all $t > 0$ and $x \in U$. Then

$$x \cdot \nabla f(x) = k f(x).$$

## Proof

Fix $x \in U$ and differentiate the identity $g(t) = f(tx) - t^k f(x) = 0$ with respect to $t$. The chain rule gives $\dfrac{d}{dt} f(tx) = \nabla f(tx)\cdot x$. At $t = 1$ this yields $\nabla f(x)\cdot x = k\, t^{k-1} f(x)\big|_{t=1} = k f(x)$. Conversely, if the identity holds on a star-shaped domain, integrating $g'(t)/g(t) = k/t$ gives homogeneity of degree $k$.

## Worked example

Let $f(x,y,z) = x^2 y + xyz$, which is homogeneous of degree $3$.

**Step 1.** Partial derivatives: $f_x = 2xy + yz$, $f_y = x^2 + xz$, $f_z = xy$.

**Step 2.** Form $x f_x + y f_y + z f_z = (2x^2 y + xyz) + (x^2 y + xyz) + xyz$.

**Step 3.** Sum: $3x^2 y + 3xyz = 3(x^2 y + xyz)$.

**Answer.** $x\cdot\nabla f = 3 f$.

**Check.** Evaluate at $(1,2,1)$: $f = 2 + 2 = 4$, so the right side is $12$. For the left side, $f_x = 6$, $f_y = 2$, $f_z = 2$, giving $1\cdot 6 + 2\cdot 2 + 1\cdot 2 = 12$. The two agree.

### Common mistake

Applying the identity to a function that is not homogeneous, such as $f = x^2 y + z$. The identity fails, and the failure is a reliable test: compute both sides and compare.
