# Orientation of surfaces

A parametrised surface has two possible orientations. The cross product of its parameter derivatives chooses one, and reversing the parameters chooses the other.

## Parametrised surfaces and their normals

For a parametrisation r(u,v), the partial derivatives r_u and r_v span the tangent plane. Their cross product r_u cross r_v is a normal vector. Its direction depends on the order of the parameters, not only on the surface as a set of points.

## Choosing the upward normal

For a graph z equal to f(x,y), the natural parametrisation has normal (-f_x, -f_y, 1). The positive z-component makes this the upward orientation. The downward orientation is its negative. A normal with a positive z-component therefore answers the upward question.

## Orientation as a sign

Swapping u and v reverses the cross product. The same geometric surface therefore has two orientations, and an oriented integral changes sign when the orientation is reversed. The surface itself has not changed, only the direction in which it is traversed.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (orientability)

A surface is orientable if it admits a continuous choice of unit normal. Every surface that is the graph of a smooth function, or a level set with nonvanishing gradient, is orientable; the Möbius band is not, and no continuous unit normal exists on it.

## Proof

For a graph $z = f(x,y)$ the normal $(-f_x, -f_y, 1)/\sqrt{1 + f_x^2 + f_y^2}$ is continuous and nowhere zero, giving an orientation. For a level set, $\nabla F/|\nabla F|$ does the same. For the Möbius band, take the parametrisation
$$r(u,v) = \Big(\big(1 + \tfrac{v}{2}\cos\tfrac{u}{2}\big)\cos u,\ \big(1 + \tfrac{v}{2}\cos\tfrac{u}{2}\big)\sin u,\ \tfrac{v}{2}\sin\tfrac{u}{2}\Big)$$
with $0 \le u \le 2\pi$ and $-1 \le v \le 1$. Its normal, followed continuously once around $u$, returns to the starting point pointing the opposite way, because the half-angle makes the band twist; a continuous choice would have to equal both $n$ and $-n$ at that point, which is impossible.

## Worked example

Orient the sphere $x^2 + y^2 + z^2 = 1$ with the outward normal and compute the flux of $F = (x,y,z)$ through it.

**Step 1.** With $F_0 = x^2 + y^2 + z^2$, $\nabla F_0 = 2(x,y,z)$, so the outward unit normal is $n = (x,y,z)$ on the sphere.

**Step 2.** $F \cdot n = x^2 + y^2 + z^2 = 1$ everywhere on the sphere.

**Step 3.** The flux is $\iint_S 1\,dS = 4\pi$, the area of the unit sphere.

**Answer.** Flux $= 4\pi$.

**Check.** By the divergence theorem the flux of $(x,y,z)$ equals $\iiint \operatorname{div} F\,dV = 3 \cdot \tfrac{4}{3}\pi = 4\pi$ over the unit ball. Agreement confirms both the orientation and the divergence computation.

### Common mistake

Flipping the normal halfway through an integral, which silently changes the sign of the answer. Fix an orientation at the start — outward for a closed surface, or the normal with positive $z$-component for a graph — and keep it.
