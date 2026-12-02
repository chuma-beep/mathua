# Diffie-Hellman Key Exchange

## Public and Private Values

Diffie-Hellman key exchange lets two parties agree on a shared secret over a public channel. They agree on a large prime p and a generator g modulo p. Each party chooses a private exponent, publishes g raised to that exponent modulo p, and keeps the exponent secret.

## The Shared Secret

The shared secret is the other party's public value raised to one's own private exponent. Both sides compute the same number because exponentiation commutes: g to the a b equals g to the b a modulo p. An eavesdropper sees g, p, g to the a and g to the b, and recovering the secret requires solving a discrete logarithm problem.

## Choosing Parameters

Security depends on choosing p and g carefully and on keeping the private exponents secret. Small parameters are fine for illustrating the arithmetic but provide no security. Real implementations use large primes, ephemeral exponents and authenticated messages so that an active attacker cannot substitute public values.

## Theorem (Diffie–Hellman reaches a shared secret, and only that secret is public)

Fix a prime $p$ and a generator $g$. Alice has secret $a$ and publishes $A=g^{a}$; Bob has secret $b$ and publishes $B=g^{b}$. Then both compute the same value
\[
K=g^{ab}\pmod p,
\]
namely Alice as $B^{a}$ and Bob as $A^{b}$, and $K$ is determined by the public data only through the computational Diffie–Hellman problem.

## Proof

$B^{a}=(g^{b})^{a}=g^{ab}=(g^{a})^{b}=A^{b}$, so the two computations agree. Recovering $K$ from $g^{a}$ and $g^{b}$ without $a$ or $b$ is the computational Diffie–Hellman problem; the only general method known is to solve a discrete logarithm, which is believed hard for suitable $p$.

## Worked example

Take $p=23$, $g=5$, Alice's $a=6$ and Bob's $b=15$.

**Step 1.** Alice's public value: $A=5^{6}$. From $5^{2}\equiv2$ and $5^{3}\equiv10$, $A=100\equiv8$.

**Step 2.** Bob's public value: $5^{15}=5^{12}\cdot5^{3}$ with $5^{12}\equiv8^{2}=64\equiv18$, so $B\equiv18\cdot10=180\equiv19$.

**Step 3.** Alice computes $B^{a}=19^{6}$: $19^{2}\equiv16$, $19^{4}\equiv3$, $19^{6}\equiv3\cdot16=48\equiv2$.

**Step 4.** Bob computes $A^{b}=8^{15}$: $8^{2}\equiv18$, $8^{4}\equiv2$, $8^{8}\equiv4$; hence $8^{15}\equiv4\cdot2\cdot18\cdot8\equiv4\cdot2=8$, $8\cdot18\equiv6$, $6\cdot8\equiv2$.

**Answer.** Both sides obtain $K=2$.

**Check.** $g^{ab}=5^{90}$ and the order of $5$ mod $23$ is $22$; since $90\equiv2\pmod{22}$, $5^{90}\equiv5^{2}=25\equiv2$, matching both computations.

### Common mistake

Believing the shared secret is $g^{a}+g^{b}$ or $g^{ab}$ computed as $(g^{a})^{b}$ with ordinary rather than modular exponentiation. The other real failure is choosing a small subgroup: if $g$ is not a generator, or $p-1$ is smooth, the discrete logarithm falls to Pohlig–Hellman and the exchange provides no security.
