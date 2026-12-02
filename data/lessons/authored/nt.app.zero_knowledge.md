# Zero-knowledge proofs

A zero-knowledge proof convinces a verifier that a statement is true without revealing why. Repeated random challenges make the soundness error shrink geometrically.

## Commit and challenge

The prover commits to a random value, the verifier issues a challenge, and the prover answers in a way that only works if the secret is known.

## Soundness error

A cheating prover passes one challenge with probability one half. Repeating the protocol independently raises the failure cost exponentially.

## Repetition count

To reach a soundness error below one part in a chosen power of two, the protocol needs that many independent repetitions.

To check your understanding, commit to a random value, compute one-round error and choose a target exponent.

Zero knowledge trades certainty for probability, and the number of repetitions is the dial that buys the certainty.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Schnorr's protocol is complete, sound and honest-verifier zero knowledge)

Let $p$ be prime, $g$ a generator, $x$ the secret and $y=g^{x}$ public. The prover sends $r=g^{k}$; the verifier sends a challenge $c$; the prover answers $s=k+cx \bmod (p-1)$. The verifier accepts iff $g^{s}=r\,y^{c}$. Then:
completeness holds for an honest prover; soundness holds in the sense that two accepting transcripts with the same $r$ and different challenges yield $x$; and the protocol is zero knowledge against an honest verifier.

## Proof

**Completeness.** $g^{s}=g^{k+cx}=g^{k}(g^{x})^{c}=r\,y^{c}$.

**Extraction.** From two accepting transcripts $(r,c,s)$ and $(r,c',s')$ with $c\ne c'$, subtract: $s-s'=x(c-c')$ modulo $p-1$ if $c-c'$ is invertible, so $x=(s-s')(c-c')^{-1}$. A prover who can answer two challenges therefore already knows $x$, so a prover without $x$ survives one challenge with probability at most $1/(\text{number of challenges})$.

**Zero knowledge.** The simulator picks $c$ and $s$ at random and sets $r=g^{s}y^{-c}$. Then $g^{s}=r\,y^{c}$ holds by construction, and $(r,c,s)$ has the same distribution as a real transcript, because for each $c$ the map $k\mapsto s$ is a bijection.

## Worked example

Run the protocol with $p=23$, $g=5$, $x=6$, $y=8$.

**Step 1.** Prover picks $k=3$ and sends $r=5^{3}=125\equiv10$.

**Step 2.** Verifier sends $c=2$.

**Step 3.** Prover answers $s=3+2\cdot6=15$.

**Step 4.** Verifier checks $g^{s}=5^{15}$ and $r\,y^{c}=10\cdot8^{2}$. Now $5^{15}\equiv19$ (as $5^{6}\equiv8$, $5^{12}\equiv18$, $5^{15}\equiv18\cdot10=180\equiv19$), and $8^{2}=64\equiv18$, so $10\cdot18=180\equiv19$. The check passes.

**Answer.** The verifier is convinced, and $r=10$ together with $s=15$ reveals nothing about $x$ beyond what $y=8$ already implied.

**Check.** If the prover instead used a wrong exponent, say $s=14$, then $5^{14}\equiv5^{15}\cdot5^{-1}\equiv19\cdot14=266\equiv13\not\equiv19$, and the verifier rejects.

### Common mistake

Committing to the same $k$ twice. Two transcripts with the same $r$ and different $c$ give $x$ outright by the extraction argument, so reuse destroys the secret. The second error is treating "the verifier learned nothing" as a claim about any verifier: the guarantee here is only against an honest verifier, and a malicious verifier needs the stronger Fiat–Shamir or a simulation argument.
