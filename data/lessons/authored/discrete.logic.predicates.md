# Nested quantifiers and their negations

A quantified statement with two quantifiers has an order, and the order changes the meaning. \(\forall x\, \exists y\, (x < y)\) says every \(x\) has some larger \(y\); \(\exists y\, \forall x\, (x < y)\) says one \(y\) is larger than every \(x\). Over the integers the first is true and the second is false, so they are not interchangeable.

## Quantifier order

Read the quantifiers left to right, and let each depend only on the variables already fixed. In \(\forall x\, \exists y\), the \(y\) may be chosen after seeing \(x\), which is why it can be a function of \(x\). In \(\exists y\, \forall x\), the \(y\) is chosen first and must work for every \(x\) afterwards.

The implication is one-directional: \(\exists y\, \forall x\, P(x,y)\) implies \(\forall x\, \exists y\, P(x,y)\), and the converse fails. Statements in the "there is a uniform choice" form are the stronger ones.

## Negating a quantified statement

Negation flips each quantifier and negates the inner statement: \(\lnot \forall x\, P(x)\) is \(\exists x\, \lnot P(x)\), and \(\lnot \exists x\, P(x)\) is \(\forall x\, \lnot P(x)\). For nested quantifiers the rule applies left to right, and the relation itself is negated only at the end.

So the negation of \(\forall x\, \exists y\, (x < y)\) is \(\exists x\, \forall y\, (x \ge y)\): some \(x\) is at least as large as every \(y\). Note that the negation of an inequality is not always a reversal, \(\ge\) is the negation of \(<\), and \(>\) is not.

## What the order costs

The two orders differ exactly in whether a witness may depend on the previous variable. A proof of \(\forall x\, \exists y\) is allowed to construct \(y\) from \(x\), so a formula such as \(y = x+1\) is a valid witness. A proof of \(\exists y\, \forall x\) must exhibit one value before any \(x\) appears, which is why such statements are rare outside finite settings and why their negations are easy to prove when they fail.

## Theorem (negating quantified statements)

For a predicate $P(x)$ over a domain $D$, the negations are $\neg(\forall x\,P(x))\equiv\exists x\,\neg P(x)$ and $\neg(\exists x\,P(x))\equiv\forall x\,\neg P(x)$.

## Proof

$\forall x\,P(x)$ fails exactly when some element of $D$ makes $P$ false, which is the statement $\exists x\,\neg P(x)$; the two are therefore true under the same assignments and are equivalent. Applying the first equivalence to $\neg P$ and negating both sides gives $\neg(\exists x\,P(x))\equiv\forall x\,\neg P(x)$. Quantifiers distribute over conjunction when the variable is not free in the other conjunct, and likewise over disjunction, which is why the rules can be pushed inward step by step.

## Worked example

Negate the continuity statement "for every $\varepsilon>0$ there is $\delta>0$ such that for all $x$, $|x-a|<\delta$ implies $|f(x)-f(a)|<\varepsilon$".

**Step 1.** In symbols: $\forall\varepsilon>0\,\exists\delta>0\,\forall x\,(|x-a|<\delta\to|f(x)-f(a)|<\varepsilon)$.

**Step 2.** Negate the outermost quantifier: $\exists\varepsilon>0\ \neg(\exists\delta>0\,\forall x\,(\cdots))$.

**Step 3.** Negate the next: $\exists\varepsilon>0\,\forall\delta>0\ \neg(\forall x\,(\cdots))$.

**Step 4.** Negate the inner universal and the implication: $\exists\varepsilon>0\,\forall\delta>0\,\exists x\,(|x-a|<\delta\wedge|f(x)-f(a)|\ge\varepsilon)$.

**Answer.** $f$ is discontinuous at $a$ exactly when some $\varepsilon>0$ defeats every $\delta$: there is an $x$ within $\delta$ of $a$ whose value is at least $\varepsilon$ away.

**Check.** For $f(x)=0$ for $x\ne0$ and $f(0)=1$ at $a=0$, take $\varepsilon=1/2$: for every $\delta$, the point $x=\delta/2$ satisfies $|x|<\delta$ and $|f(x)-1|=1\ge1/2$, so the negated statement holds.

### Common mistake

Pushing a negation through two quantifiers while keeping their types, writing $\exists\varepsilon\,\exists\delta$, is the classic error: the order $\exists\varepsilon\,\forall\delta$ is what makes the statement a failure of continuity, because the same $\varepsilon$ must survive every attempt to repair it.
