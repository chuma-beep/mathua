# Oriented surface flux

Flux measures how much of a vector field crosses a surface in a chosen direction. An oriented surface supplies the normal vector that makes the sign meaningful.

## The flux integral

The flux of F across an oriented surface is the integral of F dot n over the surface, where n is the chosen unit normal. For a graph, the unnormalised normal is enough when the area element is included. The answer is a scalar and its sign depends on the orientation.

## Upward and downward graphs

For z equal to f(x,y), the upward normal is (-f_x, -f_y, 1). The downward normal is its negative. Dotting the vector field with these normals gives expressions that differ only by an overall sign. A flux can therefore be positive, negative or zero.

## A vertical square

The surface r(u,v) equal to (u,0,v) is a vertical square in the plane y equal to zero. Its normal has no x or z component, so only the y component of the field contributes to the flux. This makes the vertical example a clean orientation test.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (flux changes sign with orientation)

For a fixed field $F$ and surface $S$, reversing the chosen unit normal changes the flux from $\Phi$ to $-\Phi$; the magnitude is unchanged. A surface is orientable exactly when a continuous unit normal can be chosen, and the two choices are the two orientations.

## Proof

The flux is $\iint_S F\cdot n\,dS$; replacing $n$ by $-n$ multiplies the integrand by $-1$ everywhere, so the integral changes sign. Continuity of $n$ on a connected surface forces exactly two choices, since two continuous unit normals differ by a continuous sign function on a connected set, which is constant.

## Worked example

Let $F=(0,0,1)$ and $S$ the unit square $0\le x,y\le1$ in the plane $z=0$.

**Step 1.** With $n=(0,0,1)$ upward, $F\cdot n=1$ and the flux is $1$.

**Step 2.** With $n=(0,0,-1)$ downward, $F\cdot n=-1$ and the flux is $-1$.

**Step 3.** Compute by projection: $\iint_{[0,1]^2}1\,dx\,dy=1$.

**Step 4.** The two answers differ only in sign, as the theorem requires.

**Answer.** $+1$ upward, $-1$ downward.

**Check.** Flipping the surface over is the same as reversing the field's component along the normal.

### Common mistake

Assuming a Möbius band has a consistent flux. It has no continuous unit normal, so the integral over the whole band is not defined without cutting it.
