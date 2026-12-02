# Confounding and the backdoor criterion

A causal question asks what happens under an intervention: what would the outcome be if treatment were set to \(t\), written \(P(Y \mid do(T=t))\). The observed conditional \(P(Y \mid T=t)\) is not the same quantity, because the people who received treatment were not chosen at random. Confounding is the part of that difference that comes from a common cause of treatment and outcome.

## The backdoor path

Write a directed acyclic graph with nodes \(T\) for treatment, \(Y\) for outcome and \(C\) for a common cause. The canonical confounding graph has edges \(C \to T\), \(C \to Y\) and \(T \to Y\). The edge \(T \to Y\) is the causal path we want. The path \(T \leftarrow C \to Y\) leaves \(T\) through its incoming edge and reaches \(Y\) without following the causal edge; it is a **backdoor path**.

Association flows along a path unless the path is blocked. For a set of variables \(S\):

- a chain \(A \to B \to C\) or a fork \(A \leftarrow B \to C\) is blocked by \(S\) when the middle node \(B\) lies in \(S\);
- a collider \(A \to B \leftarrow C\) is blocked by \(S\) when neither \(B\) nor any descendant of \(B\) lies in \(S\), and is **opened** when \(B\) or a descendant is conditioned on.

A path is blocked by \(S\) if at least one node on it blocks it in this sense, and \(S\) **d-separates** \(X\) from \(Y\) when \(S\) blocks every path between them. The collider rule is the one that surprises people: \(T \to C \leftarrow Y\) has no association between its ends until \(C\) is held fixed, and then the two ends become associated. Conditioning on a collider is not a harmless extra control; it creates the confounding it was meant to remove. Descendants count too, because fixing a descendant carries information about its parent.

Checking that a set is a valid adjustment set is therefore a graph computation, not a rule of thumb about which variables sound relevant.

## Adjustment

The **backdoor criterion** says: a set \(S\) is admissible for the effect of \(T\) on \(Y\) when

1. every backdoor path from \(T\) to \(Y\) is blocked by \(S\), and
2. no element of \(S\) is a descendant of \(T\).

When such an \(S\) exists, the effect is identified by the **adjustment formula**

\[
P(Y \mid do(T=t)) = \sum_{s} P(Y \mid T=t, S=s)\, P(S=s).
\]

In expectation form, the adjusted difference is a weighted average of the within-stratum differences, with weights given by the distribution of \(S\). The formula holds when the graph and the backdoor criterion are correct and the conditional probabilities are consistently estimated; it does not require a particular functional form.

**Example.** Here is a table where the unadjusted comparison has the wrong sign. Two equally large strata, a low-risk stratum \(A\) and a high-risk stratum \(B\), record a binary outcome:

| Stratum | Treated | Events | Untreated | Events |
| --- | --- | --- | --- | --- |
| \(A\) | 10 | 1 (10%) | 190 | 38 (20%) |
| \(B\) | 190 | 152 (80%) | 10 | 9 (90%) |

Within each stratum treatment is better by ten percentage points. Overall the treated group has \(153/200 = 76.5\%\) events and the untreated group \(47/200 = 23.5\%\), so the unadjusted comparison says treatment is far worse. The treated group is concentrated in the high-risk stratum, so the comparison is measuring the stratum, not the treatment. Adjustment with weights \(1/2\) and \(1/2\) gives

\[
\tfrac12(0.10) + \tfrac12(0.80) = 0.45, \qquad \tfrac12(0.20) + \tfrac12(0.90) = 0.55,
\]

a difference of \(-0.10\): treatment lowers the event rate by ten percentage points, which is the effect in this table.

## The bias

The observed difference decomposes as the average treatment effect plus a selection term:

\[
E[Y \mid T=1] - E[Y \mid T=0] = \mathrm{ATE} + b,
\]

where \(b\) collects the association that flows along backdoor paths. Only under additional structure does \(b\) take the familiar product form. If the outcome is linear and constant-effect,

\[
Y = \tau T + \beta C + \varepsilon, \qquad E[\varepsilon \mid T, C] = 0,
\]

then

\[
b = \beta\,\bigl(E[C \mid T=1] - E[C \mid T=0]\bigr) = \beta\,\delta,
\]

with \(\delta\) the imbalance in the confounder between the groups. The bias vanishes exactly when \(\beta = 0\) (the confounder does not affect the outcome) or \(\delta = 0\) (the groups are balanced), which is what randomisation achieves. With a binary outcome, a nonlinear link or treatment effects that vary across people, the additive decomposition still holds by definition of the selection term, but the product formula \(\beta\delta\) does not; it is a special case, not the general statement.

Adjusting for a collider makes \(b\) worse rather than zero, and adjusting for a descendant of \(T\) removes part of the effect itself. That is why the criterion is stated on the graph before any data are seen.

## Theorem (omitted confounders bias the estimated effect)

If $Z$ affects both treatment $X$ and outcome $Y$, the crude difference in means estimates the causal effect plus the confounding term; for linear models with $Y=\tau X+\beta Z+\varepsilon$ and $X=\gamma Z+\delta$, the omitted-variable bias is $\beta\gamma$.

## Proof

Regressing $Y$ on $X$ alone gives coefficient $\tau+\beta\gamma$ when $Z$ is omitted, because $X$ and $Z$ are correlated through $\gamma$. Formally, the probability limit of the simple regression coefficient is $\tau+\beta\,\mathrm{Cov}(X,Z)/\mathrm{Var}(X)=\tau+\beta\gamma$ when $Z$ is the only confounder. Including $Z$ removes the term.

## Worked example

**Step 1.** True effect $\tau=2$, confounder effect on $Y$ is $\beta=3$, and $Z$ shifts $X$ by $\gamma=1$.
**Step 2.** The crude comparison estimates $2+3(1)=5$.
**Step 3.** Adjusting for $Z$ recovers $2$.

**Answer.** crude estimate 5, adjusted estimate 2.

**Check.** The bias $3$ equals $\beta\gamma$, which the formula predicts exactly.

### Common mistake

adjusting for a variable that lies on the causal path from $X$ to $Y$; that removes part of the effect and biases the estimate downward.
