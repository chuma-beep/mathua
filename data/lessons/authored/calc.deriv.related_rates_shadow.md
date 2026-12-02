# Related rates: shadow length

A shadow problem relates the motion of a person to the motion of the shadow tip through similar triangles.

## Similar triangles

The height of the light and the height of the person form similar triangles with the shadow. The ratio of heights equals the ratio of distances. The shadow length is proportional to the person's distance from the light.

## Shadow rate

Differentiate the similarity relation with respect to time. The light height is constant. The shadow rate is the person's rate multiplied by the height ratio.

## The tip distance

The shadow tip distance is the sum of the person's distance and the shadow length. Differentiating gives the tip rate. The ratio of the tip rate to the person's rate is constant.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (A walking shadow)

A lamp of height \(H\) stands a distance \(x\) from a person of height \(h<H\). The shadow length \(s\) satisfies
\[
\frac{s}{x+s}=\frac{h}{H},\qquad s=\frac{h}{H-h}x.
\]
Therefore
\[
\frac{ds}{dt}=\frac{h}{H-h}\frac{dx}{dt},
\]
and the tip of the shadow, at distance \(x+s=\frac{H}{H-h}x\), moves at \(\frac{H}{H-h}\frac{dx}{dt}\).

## Proof

The lamp, the person and the shadow tip form two similar right triangles: the small one has height \(h\) and base \(s\), and the large one has height \(H\) and base \(x+s\). Similarity gives \(s/(x+s)=h/H\). Cross-multiplying,
\[
Hs=hx+hs,\qquad (H-h)s=hx,
\]
so \(s=hx/(H-h)\). Differentiating with respect to \(t\) gives the shadow rate, and adding \(dx/dt\) gives the tip rate.

## Worked example

A \(6\) m lamp and a \(2\) m person walk apart at \(1.5\) m/s. Then \(s=\frac{2}{4}x=\frac{x}{2}\), so
\[
\frac{ds}{dt}=0.75\ \text{m/s},\qquad \frac{d(x+s)}{dt}=1.5+0.75=2.25\ \text{m/s}.
\]

**Answer.** The shadow lengthens at \(0.75\) m/s and its tip moves at \(2.25\) m/s.

**Check.** The ratio \(H/(H-h)=6/4=1.5\) multiplies the walking speed \(1.5\) to give the tip speed \(2.25\), matching the direct sum.

### Common mistake

The shadow does not grow at the walking speed. It grows at the fraction \(h/(H-h)\) of it. A second error is to measure the shadow from the lamp instead of from the person, which changes the similar-triangle ratio.
