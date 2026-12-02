# Pullback of a differential form

A pullback transports a differential form through a map. It substitutes the map into the form and applies the chain rule to the differentials.

## Pullback of one-forms

For a map phi, the pullback phi star of dx is the differential of the x-component of phi. If x is a times u, then phi star dx is a du. The coefficient is the corresponding partial derivative.

## Pullback of two-forms

A two-form pulls back by wedging the pulled-back one-forms. For the linear map (u,v) to (a u,b v), dx wedge dy becomes a b du wedge dv. The determinant of the linear map is the coefficient.

## The Jacobian factor

The pullback of a top-degree form contains the Jacobian determinant. That determinant is exactly the factor by which the map scales oriented area. A negative determinant reverses orientation.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (pullback commutes with $d$)

Let $F : M \to N$ be smooth and $\omega$ a $k$-form on $N$. Define $(F^*\omega)_p(v_1,\ldots,v_k) = \omega_{F(p)}(dF_p v_1, \ldots, dF_p v_k)$. Then $F^*$ is linear, satisfies $F^*(\alpha \wedge \beta) = F^*\alpha \wedge F^*\beta$, and commutes with the exterior derivative: $d(F^*\omega) = F^*(d\omega)$.

## Proof

Linearity and the product rule follow from multilinearity of $\omega$ and the linearity of $dF_p$; the wedge product is built from the same alternating multilinear evaluation, so pulling back distributes over it. For the commutation with $d$, it suffices to check on a function and on a basic form $f\, dy^{j_1}\wedge\cdots$. On a function, $F^*(df) = d(f \circ F)$ is the chain rule: $(f\circ F)_i = \sum_j (\partial_j f)(F)\, \partial_i F_j$. Since $F^*$ is multiplicative and $d$ satisfies the graded Leibniz rule on both sides, the identity extends to all forms.

## Worked example

Let $F(u,v) = (u, v, u+v)$ from $\mathbb{R}^2$ to $\mathbb{R}^3$ and $\omega = x\, dy \wedge dz$.

**Step 1.** Pull back the coefficient: $F^*x = u$.

**Step 2.** Pull back the $1$-forms: $F^*(dy) = dv$ and $F^*(dz) = d(u+v) = du + dv$.

**Step 3.** Wedge them: $dv \wedge (du + dv) = dv \wedge du + dv \wedge dv = -\,du \wedge dv$.

**Answer.** $F^*\omega = u \cdot (-du \wedge dv) = -u\, du \wedge dv$.

**Check.** Compute the other way: $d\omega = dx \wedge dy \wedge dz$, and $F^*(dx\wedge dy\wedge dz) = du \wedge dv \wedge (du + dv) = 0$ because each term repeats a factor. And $d(F^*\omega) = d(-u\, du\wedge dv) = -du \wedge du \wedge dv = 0$. Both agree.

### Common mistake

Pulling back $dz$ as $dz$ rather than as $d(u+v)$. The pullback acts on the coordinate functions through $F$; forgetting that turns the correct $-u\,du\wedge dv$ into the zero form because $dv \wedge dz$ would look constant.
