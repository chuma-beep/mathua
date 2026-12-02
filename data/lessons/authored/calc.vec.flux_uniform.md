# Flux through a surface

## Flux as a flow rate

Flux measures how much of a field crosses a surface. It is largest when the field is perpendicular to the surface and zero when the field is parallel to it, because a field flowing along a surface never crosses it.

For a field of constant strength \(c\) perpendicular to a flat surface of area \(A\), the flux is simply \(cA\).

## A uniform field

The field \((0, 0, 5)\) through a rectangle with sides 3 and 4 lying in the plane \(z = 0\) has flux \(5 \times 12 = 60\) when the surface is oriented upward. Orienting it downward makes the flux \(-60\), because the field then crosses in the negative direction.

For a uniform field only the faces that the field meets contribute, which is why the answer is one product rather than a sum over every face.

## Orientation

A surface has two sides, so a flux needs a choice of which way is positive. For a closed surface the convention is outward, and for an open one it is stated rather than assumed.

Reversing the orientation flips the sign, which is the same rule that reversing a line integral's direction follows.

## Theorem (flux of a uniform field is the projected area)

Let $F$ be a constant field and $S$ an oriented surface with unit normal $n$. Then $\iint_S F\cdot n\,dS=(F\cdot n)\,|S|$ when $n$ is constant, and in general $\iint_S F\cdot n\,dS=|F|\cdot\operatorname{area}(\text{projection of }S\text{ onto a plane normal to }F)$.

## Proof

For constant $F$ the integrand $F\cdot n$ factors out when $n$ is constant. In the general case, rotate so that $F=|F|e_3$; then $F\cdot n=|F|n_3$ and $n_3\,dS=dx\,dy$ is the signed area element of the projection onto the $xy$-plane, because the graph $z=g(x,y)$ has $n_3\,dS=dx\,dy$. Integrating gives the signed projected area.

## Worked example

Let $F=(0,0,1)$ and $S$ the disc of radius $2$ in the plane $z=3$, oriented upward.

**Step 1.** $n=(0,0,1)$ is constant and $F\cdot n=1$.

**Step 2.** The area of the disc is $\pi\cdot2^2=4\pi$.

**Step 3.** The flux is $1\cdot4\pi=4\pi$.

**Step 4.** The projection onto the $xy$-plane is the same disc, area $4\pi$, consistent with the theorem.

**Answer.** Flux $=4\pi$.

**Check.** A uniform upward field passes through a horizontal disc exactly once per unit area.

### Common mistake

Multiplying by the area of a *tilted* surface without the cosine factor. A field parallel to a plane contributes zero flux through it however large the area.
