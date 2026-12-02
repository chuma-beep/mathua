# Modulus of a Complex Number

**Modulus:** For $z=a+bi$, the modulus is $|z|=\sqrt{a^2+b^2}$, the distance from $z$ to the origin. It satisfies $|z|^2=z\bar{z}$.

## Worked: modulus of 3+4i

Find $|3+4i|$:
1. Square the parts: $a^2=9$ and $b^2=16$.
2. Add: $|z|^2=9+16=25$.
3. Take the root: $|z|=\sqrt{25}=5$.

So the modulus is ordinary Euclidean distance: $|a+bi|$ is the hypotenuse of the right triangle with legs $|a|$ and $|b|$.

## Worked: modulus squared via the conjugate

Check $|z|^2=z\bar{z}$ on $z=3+4i$:
1. Form the conjugate: $\bar{z}=3-4i$.
2. Multiply: $z\bar{z}=(3+4i)(3-4i)=9+12i-12i+16=25$.
3. Compare with $|z|^2=25$ from the previous computation, they agree.

So $|z|^2=z\bar{z}$ in general: the cross terms cancel, leaving $a^2+b^2$.

## Worked: triangle inequality on two vectors

Test $|z+w| \le |z|+|w|$ with $z=3+4i$ and $w=5+12i$:
1. Read the moduli: $|z|=5$ and $|w|=13$, so $|z|+|w|=18$.
2. Add: $z+w=8+16i$.
3. Take the modulus: $|z+w|=\sqrt{64+256}=\sqrt{320}$, and $\sqrt{320} < 18$ since $18^2=324$.

So $|z+w| \le |z|+|w|$ holds here; in general the direct path never exceeds the detour through $w$.

## Worked example

Find the modulus of $z = -8 + 6i$ and verify the triangle inequality for $z$ and $w = 1 + 2i$.

**Step 1.** $|z| = \sqrt{64 + 36} = 10$.

**Step 2.** $|w| = \sqrt{1 + 4} = \sqrt5 \approx 2.236$.

**Step 3.** $z + w = -7 + 8i$, whose modulus is $\sqrt{49 + 64} = \sqrt{113} \approx 10.63$, below $10 + 2.236$.

**Answer.** $|z| = 10$, and $|z + w| = \sqrt{113} \le 12.236$.

**Check.** The inequality is strict because $z$ and $w$ point in different directions; equality would require $w = \lambda z$ with $\lambda \ge 0$.

## Theorem (The modulus is multiplicative)

For all $z, w \in \mathbb{C}$, $|zw| = |z||w|$ and $|z + w| \le |z| + |w|$.

## Derivation

$|zw|^2 = (zw)\overline{(zw)} = z\bar z w\bar w = |z|^2|w|^2$, and moduli are nonnegative, so taking square roots gives multiplicativity. For the triangle inequality, expand $|z+w|^2 = |z|^2 + |w|^2 + 2\operatorname{Re}(z\bar w)$ and bound $\operatorname{Re}(z\bar w) \le |z\bar w| = |z||w|$; then $|z+w|^2 \le (|z| + |w|)^2$.
