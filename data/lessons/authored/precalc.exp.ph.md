# The pH scale

The pH of a solution is the negative base-ten logarithm of its hydrogen ion concentration. A decrease of one pH unit means ten times more acidity.

## The definition

pH equals minus the logarithm of the concentration in moles per litre, so a concentration of ten to the minus seven has pH seven.

## Converting back

The concentration is ten raised to the negative pH, which turns a pH difference into a ratio of concentrations.

## Neutrality

Pure water at room temperature has pH seven. Values below seven are acidic and values above seven are basic.

To check your understanding, take the concentration, negate the pH and compare with seven.

The minus sign in the definition is what makes a larger pH mean a smaller concentration.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (pH is the negative base-ten logarithm of hydrogen-ion concentration)

$\mathrm{pH}=-\log_{10}[\mathrm{H}^+]$. A tenfold decrease in $[\mathrm{H}^+]$ raises pH by exactly 1, and a change of $d$ pH units changes concentration by the factor $10^{-d}$.

## Proof

Let $[\mathrm{H}^+]=10^{-p}$. Then $\mathrm{pH}=-\log_{10}10^{-p}=p$. Multiplying the concentration by $10^{-d}$ adds $-d$ to $\log_{10}[\mathrm{H}^+]$, hence adds $d$ to pH.

## Worked example

A solution has $[\mathrm{H}^+]=2.5\times10^{-4}$.

**Step 1.** $\log_{10}(2.5\times10^{-4})=\log_{10}2.5-4=0.397940-4=-3.602060$.

**Step 2.** $\mathrm{pH}=3.602$.

**Step 3.** Diluting tenfold gives $[\mathrm{H}^+]=2.5\times10^{-5}$, pH $4.602$.

**Answer.** pH 3.60, and 4.60 after a tenfold dilution.

**Check.** $10^{-3.602}=2.50\times10^{-4}$.

### Common mistake

Using natural logarithms, which would report $\ln(2.5\times10^{-4})=-8.294$ and a "pH" of 8.29, an answer on a different scale entirely.

## Theorem (pH and pOH sum to the ion-product constant's p-value)

At 25 degrees Celsius $[\mathrm{H}^+][\mathrm{OH}^-]=10^{-14}$, so $\mathrm{pH}+\mathrm{pOH}=14$.
