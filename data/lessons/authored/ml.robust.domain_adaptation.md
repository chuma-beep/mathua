# Domain adaptation

Domain adaptation transfers a model from a source domain with labels to a target domain without them. It assumes the two domains share something worth transferring.

## The discrepancy

The source and target feature distributions differ, and the discrepancy measures that difference. Minimising it aligns the representations.

## The sample sizes

With \(m\) source and \(n\) target points the adaptation sees both sets. The target labels are absent, so the objective uses only its features.

## The assumption

Adaptation needs the label rule to be shared or close. Without that assumption no method can identify the target rule.

To check your understanding, measure the difference, count the source and share the label rule.

Domain adaptation aligns representations so a source model transfers.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (domain adaptation aligns feature distributions)

With labelled source data and unlabelled target data, adaptation minimises a source risk plus a discrepancy between the feature distributions, such as the MMD $\|\mu_S-\mu_T\|^2$; the target risk is then bounded by the source risk plus the discrepancy plus the error of the ideal joint hypothesis.

## Proof

The bound decomposes the target risk into the source risk on the same classifier, the difference of risks across domains, and the risk of the best classifier for both. The difference of risks is controlled by how far the feature distributions are apart, which is the discrepancy term, while the ideal joint error is irreducible and measures the conflict between the tasks.

## Worked example

**Step 1.** Source features have mean 0, target features mean 1, unit variance.
**Step 2.** The MMD between the two is about $(\Delta\mu)^2=1$ under a linear kernel.
**Step 3.** After centring each domain, the MMD falls to near 0.

**Answer.** MMD from 1 to near 0 after alignment.

**Check.** The bound's second term vanishes, so the target risk approaches the source risk as long as the label functions agree.

### Common mistake

aligning the marginal distributions when the label functions differ; the alignment then destroys the information needed for the target task.
