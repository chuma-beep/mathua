# Conformal Mappings

**Conformal:** An analytic $f$ with $f'(z_0) \ne 0$ preserves angles and orientation at $z_0$. Where the derivative vanishes the map folds angles instead; Mobius transformations are conformal everywhere on the sphere.

## Worked: e to the z is conformal everywhere

Check $f(z)=e^z$:
1. Differentiate: $f'(z)=e^z$.
2. Test for zeros: $|e^z|=e^x > 0$ for every $z$, so $f'$ never vanishes.
3. Conclude $f$ is conformal at every point: vertical lines go to circles and horizontal lines to rays, meeting at the same angles.

So nonzero derivative is the whole test: analytic plus $f' \ne 0$ preserves the angles between curves.

## Worked: z squared doubles angles at zero

Track two rays under $w=z^2$ at the origin:
1. Take rays at angles $\theta$ and $\theta+\phi$ leaving 0.
2. Square: their images leave 0 at angles $2\theta$ and $2\theta+2\phi$.
3. Compare: the opening angle $\phi$ becomes $2\phi$.

So $w=z^2$ is not conformal at 0 where $w'=0$: critical points multiply angles by the vanishing order, and conformality holds only away from them.

## Worked: Mobius maps are conformal on the sphere

Check $w=(az+b)/(cz+d)$ with $ad-bc \ne 0$:
1. Differentiate by the quotient rule: $w'=(ad-bc)/(cz+d)^2$.
2. Test for zeros: the numerator $ad-bc$ is a nonzero constant, so $w'$ never vanishes.
3. Conclude conformality at every point, including $\infty$ after the chart change.

So every Mobius transformation is a conformal automorphism of the sphere; they are exactly the bijective conformal self-maps.

## Theorem (analytic maps with non-zero derivative preserve angles)

Let $f$ be analytic at $z_0$ with $f'(z_0)\ne0$. Then $f$ preserves the magnitude and orientation of angles between smooth curves through $z_0$.

## Proof

Let $\gamma_1,\gamma_2$ be smooth curves through $z_0$ with tangents $v_1,v_2$. Differentiating $f\circ\gamma_j$ at the parameter of $z_0$ gives tangent $f'(z_0)v_j$. Multiplication by the fixed non-zero complex number $f'(z_0)=re^{i\varphi}$ scales every vector by $r$ and rotates every vector by the same angle $\varphi$. Therefore the angle from $f'(z_0)v_1$ to $f'(z_0)v_2$ equals the angle from $v_1$ to $v_2$: both magnitudes are unchanged by the common factor $r$ and both directions are shifted by $\varphi$.

## Worked example

Map $f(z)=z^2$ and look at $z_0=i$.

**Step 1.** $f'(z)=2z$, so $f'(i)=2i$, of modulus $2$ and argument $\pi/2$.

**Step 2.** Take the two curves through $i$: the vertical line $z=i+t$ (tangent $1$) and the horizontal line $z=t+i$ (tangent $i$). The angle from $1$ to $i$ is $\pi/2$.

**Step 3.** Images near $f(i)=-1$: $f(i+t)=-1+2it-t^2$, tangent $2i$; $f(t+i)=-1-2t+t^2$, tangent $-2$. The angle from $2i$ to $-2$ is again $\pi/2$.

**Answer.** The right angle at $i$ maps to a right angle at $-1$, scaled by $2$ and rotated by $\pi/2$.

**Check.** The Jacobian of $(x,y)\mapsto(x^2-y^2,2xy)$ at $(0,1)$ is $\begin{pmatrix}0&-2\\2&0\end{pmatrix}$, a rotation by $\pi/2$ scaled by $2$; a rotation is conformal with factor $2$.

### Common mistake

The condition $f'(z_0)\ne0$ is essential, and its failure can multiply angles by an integer. At $z_0=0$ the map $f(z)=z^2$ sends the half-lines at angles $0$ and $\pi$ to the same ray, so an angle of $\pi$ becomes $0$ and angles are doubled rather than preserved; $z\mapsto z^n$ multiplies angles at the origin by $n$.
