# ElGamal encryption

ElGamal encryption randomises a Diffie-Hellman exchange. The sender creates a fresh ephemeral exponent, and the receiver's private key removes it.

## The public key

The receiver publishes a prime, a generator and the generator raised to the private exponent. Recovering the exponent is the discrete logarithm problem.

## The ciphertext

The sender picks an ephemeral exponent k and sends the generator raised to k. The second component multiplies the message by the shared secret.

## Decryption

The receiver raises the first component to the private exponent. Dividing it out of the second component leaves the message.

To check your understanding, choose a generator, draw an ephemeral exponent and raise the first part.

ElGamal is Diffie-Hellman used as a lock: the ephemeral exponent makes each ciphertext different even for the same message.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (ElGamal decryption recovers the message)

Let $p$ be prime and $g$ a generator of $(\mathbb Z/p)^{\times}$. The private key is $x$, the public key is $(p,g,h=g^{x})$. To encrypt $m$ the sender picks $k$ and transmits $(c_1,c_2)=(g^{k},\,m h^{k})$. Then
\[
c_2\cdot\bigl(c_1^{x}\bigr)^{-1}\equiv m\pmod p .
\]

## Proof

Compute $c_1^{x}=(g^{k})^{x}=g^{kx}=h^{k}$, so $c_2\cdot(c_1^{x})^{-1}=mh^{k}\cdot(h^{k})^{-1}=m$. The inverse exists because $h^{k}$ is a unit: it is a power of the generator $g$.

## Worked example

Take $p=23$, $g=5$, private key $x=6$, message $m=7$, random $k=3$.

**Step 1.** Public key $h=g^{x}=5^{6}$. Since $5^{2}=2$ and $5^{3}=10$, we get $5^{6}=100\equiv8\pmod{23}$.

**Step 2.** $c_1=g^{k}=5^{3}=125\equiv10$.

**Step 3.** $h^{k}=8^{3}=512=22\cdot23+6$, so $h^{k}\equiv6$. Then $c_2=mh^{k}=7\cdot6=42\equiv19$.

**Step 4.** Decrypt: $c_1^{x}=10^{6}$. Now $10^{2}\equiv8$ and $10^{4}\equiv18$, so $10^{6}\equiv18\cdot8=144\equiv6$. The inverse of $6$ mod $23$ is $4$, since $6\cdot4=24\equiv1$. Hence $m\equiv19\cdot4=76\equiv7$.

**Answer.** Ciphertext $(10,19)$ decrypts to $7$.

**Check.** $g^{kx}=5^{18}$: since $5^{6}\equiv8$, $5^{18}\equiv8^{3}\equiv6$, matching $c_1^{x}$, as the proof requires.

### Common mistake

Reusing the ephemeral $k$ for two messages. Then $c_1$ repeats, and an attacker forms the ratio $c_2/c_2'=m/m'$, recovering the plaintext ratio without any discrete logarithm. Randomness per message is not a detail; it is the security.
