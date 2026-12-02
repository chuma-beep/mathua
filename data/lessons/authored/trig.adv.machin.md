# Machin's formula

Machin-like formulas express pi through combinations of arctangents.

## The idea

Machin-like formulas express pi through combinations of arctangents. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

Use the stated coefficient and the two arctangent denominators. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The coefficients and denominators are positive integers. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Machin's formula)

$\frac{\pi}{4} = 4\arctan\frac{1}{5} - \arctan\frac{1}{239}$.

## Proof

Compute $2\arctan(1/5) = \arctan(5/12)$ by the double-angle formula, then $4\arctan(1/5) = \arctan(120/119)$ by applying the addition formula again. Subtracting $\arctan(1/239)$ via the subtraction form gives $\tan = \frac{120/119 - 1/239}{1 + 120/(119\cdot239)} = 1$, and all intermediate values lie in the principal range so the arctangent identity holds without correction.

## Worked example

Use Machin's formula to get $\pi$ to six digits.

**Step 1.** $\arctan(1/5) \approx 0.1973955598$.

**Step 2.** $4$ times that is $0.7895822393$.

**Step 3.** $\arctan(1/239) \approx 0.0041840760$, and the difference times $4$ is $3.1415926536$.

**Answer.** The formula reproduces $\pi$ to the shown digits.

**Check.** The error after these few terms is below $10^{-10}$, and the known value of $\pi$ matches, confirming the identity numerically.

### Counterexample

The formula's speed comes from the small arguments, and a naive arctangent series at $x = 1$ converges far too slowly. The identity $\pi/4 = \arctan 1$ is exact but its series needs thousands of terms for a few digits, while Machin's needs a handful. The algebraic identity is the same in both cases; the numerical content is in the choice of arguments.
