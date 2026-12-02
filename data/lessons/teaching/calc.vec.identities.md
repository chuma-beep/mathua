# Vector Identities

**Vector identities:** the algebraic relationships among gradient, divergence and curl, above all that the divergence of a curl and the curl of a gradient both vanish.

## The two vanishing composites

The divergence of the curl of any smooth field is zero, and the curl of the gradient of any smooth scalar field is zero. Both statements follow from the equality of mixed partial derivatives: the operators combine second derivatives in a way that cancels pairwise, because swapping the order of differentiation does not change the result. The two identities are the reason the gradient fields and the curl fields form separate families, the irrotational and the solenoidal fields, and every further identity is built from them.

## Reading the language

Curl zero means the field has no local rotation and, on a simply connected domain, is a gradient field, so its line integrals are path-independent. Divergence zero means the field has no sources or sinks and is a curl field locally. The two operators are adjoint to the gradient under the integral formulas, which is why Green's identities, the divergence theorem and Stokes's theorem all express one in terms of the others. The vocabulary of potentials depends entirely on these two vanishing composites.

## A capstone to the domain

These identities collect the vector calculus of the domain into a small algebra: the gradient turns a scalar into a vector, the divergence and curl turn a vector into a scalar and a vector, and the compositions that make sense either vanish or produce the Laplacian. The three integral theorems are then the statements that the operators integrate by parts, moving a derivative from the field to the weight. Recognising an identity is what lets a surface integral be recognised as a volume integral and so be evaluated.

## Theorem (the two vanishing identities)

For a $C^2$ scalar field $f$ and a $C^2$ vector field $F$,
$$\operatorname{curl} \nabla f = 0 \qquad \text{and} \qquad \operatorname{div} \operatorname{curl} F = 0.$$

## Proof

In coordinates, $\nabla f = (f_x, f_y, f_z)$ and
$$\operatorname{curl} \nabla f = (f_{zy} - f_{yz},\ f_{xz} - f_{zx},\ f_{yx} - f_{xy}),$$
which vanishes by equality of mixed partials for a $C^2$ field. For the second, write $F = (P,Q,R)$; then $\operatorname{curl} F = (R_y - Q_z,\ P_z - R_x,\ Q_x - P_y)$ and
$$\operatorname{div} \operatorname{curl} F = (R_{yx} - Q_{zx}) + (P_{zy} - R_{xy}) + (Q_{xz} - P_{yz}) = 0$$
after grouping the six mixed partials into three cancelling pairs.

## Worked example

Verify both identities for $f(x,y,z) = x^2 y z$.

**Step 1.** $\nabla f = (2xyz,\ x^2 z,\ x^2 y)$.

**Step 2.** $\operatorname{curl} \nabla f = \big(\partial_y(x^2 y) - \partial_z(x^2 z),\ \partial_z(2xyz) - \partial_x(x^2 y),\ \partial_x(x^2 z) - \partial_y(2xyz)\big)$.

**Step 3.** That is $(x^2 - x^2,\ 2xy - 2xy,\ 2xz - 2xz) = (0,0,0)$.

**Step 4.** Now take $F = (yz,\ xz,\ xy)$, whose curl is $(x - x,\ y - y,\ z - z) = 0$, hence its divergence is $0$ as well; a field with zero curl is a gradient, and the divergence of a gradient is the Laplacian, here $0 + 0 + 0$.

**Answer.** Both identities hold; $\operatorname{curl}\nabla f = 0$ and $\operatorname{div}\operatorname{curl}F = 0$.

**Check.** Consistency: $\operatorname{div}\nabla f = 2yz + 0 + 0 = 2yz$, matching the trace of the Hessian $\begin{pmatrix} 2yz & 2xz & 2xy \\ 2xz & 0 & x^2 \\ 2xy & x^2 & 0\end{pmatrix}$, whose off-diagonal symmetry is what makes the curl vanish.

### Common mistake

Concluding that a field with zero divergence is a curl, or that a field with zero curl is always a gradient. The first is false in general (the rotation field has zero divergence and nonzero curl is consistent, but zero divergence does not produce a vector potential on every domain), and the second needs a simply connected domain: $(-y, x)/(x^2+y^2)$ has zero curl on the punctured plane yet its circulation around the origin is $2\pi$.
