# Measurable functions

A measurable function pulls measurable sets back to measurable sets. Indicators, continuous compositions and suprema of measurable functions are measurable.

## Indicator functions

An indicator is one on its set and zero outside it. At a point it answers a membership question. It is measurable when its set is measurable.

## Continuous composition

If f is measurable and g is continuous, the composition g of f is measurable. The preimage of an open set under g is open, and its preimage under f is measurable. Continuity supplies the bridge.

## Suprema

The supremum of finitely many measurable functions is measurable. At each point it is the largest of the values. The preimage of a ray is a finite union of measurable preimages.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Measurability is preserved by algebraic operations)

If $f, g : X \to \mathbb{R}$ are measurable and $c \in \mathbb{R}$, then $f + g$, $cf$, $fg$, $\max(f,g)$ and $\min(f,g)$ are measurable. Moreover $f$ is measurable if and only if $\{f > \alpha\}$ is measurable for every rational $\alpha$.

## Proof

For sums, write $\{f + g > \alpha\} = \bigcup_{q \in \mathbb{Q}}\left(\{f > q\} \cap \{g > \alpha - q\}\right)$, a countable union of measurable sets. Scalar multiples and products follow from $\{fg > \alpha\}$ expressed through rational level sets, and the lattice operations from $\{\max(f,g) > \alpha\} = \{f > \alpha\} \cup \{g > \alpha\}$. The rational-level criterion holds because every open ray $(a, \infty)$ is a countable union of rational rays $(q,\infty)$ with $q > a$, and conversely rational $\alpha$ are real numbers.

## Worked example

Show the Dirichlet function is measurable.

**Step 1.** Write $D = \mathbf{1}_{\mathbb{Q}}$.

**Step 2.** For $\alpha < 0$ the set $\{D > \alpha\}$ is $X$; for $0 \le \alpha < 1$ it is $\mathbb{Q}$; for $\alpha \ge 1$ it is empty.

**Step 3.** $\mathbb{Q}$ is measurable, being a countable union of points, and $X$ and $\emptyset$ are measurable.

**Answer.** $D$ is measurable, with $\{D > \alpha\}$ measurable for every $\alpha$.

**Check.** The three cases cover all real $\alpha$ and each level set is Borel, so the criterion holds with room to spare.

### Counterexample

Not every function is measurable, and the construction of a counterexample needs the axiom of choice. Let $V$ be a Vitali set of representatives of the cosets of $\mathbb{Q}$ in $\mathbb{R}$, and take $f = \mathbf{1}_V$. If $f$ were measurable, then $V$ would be measurable, and countable additivity over the rational translates $V + q$, which partition a bounded interval up to a null set, would force the measure of $V$ to satisfy both $0$-sum and a positive total. Since no such number exists, $f$ is not measurable.
