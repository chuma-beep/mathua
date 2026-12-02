# Cryptography: The RSA Algorithm

**RSA** (Rivest–Shamir–Adleman) is a public-key cryptosystem that uses number theory to secure communication.

## Key Generation

1. Choose two large distinct primes $p$ and $q$.
2. Compute $n = pq$ and $\phi(n) = (p-1)(q-1)$.
3. Choose $e$ such that $1 < e < \phi(n)$ and $\gcd(e, \phi(n)) = 1$.
4. Compute $d \equiv e^{-1} \pmod{\phi(n)}$ (the modular inverse).
5. **Public key:** $(n, e)$. **Private key:** $d$.

## Encryption

To send a message $m$ (as an integer with $0 \le m < n$):
$$c \equiv m^e \pmod{n}$$

## Decryption

To recover $m$ from $c$:
$$m \equiv c^d \pmod{n}$$

## Why it works

By Euler's theorem, $m^{\phi(n)} \equiv 1 \pmod{n}$ for $\gcd(m, n) = 1$.
Since $ed \equiv 1 \pmod{\phi(n)}$, we have $ed = 1 + k\phi(n)$, so:
$$c^d \equiv (m^e)^d = m^{ed} = m^{1 + k\phi(n)} = m \cdot (m^{\phi(n)})^k \equiv m \cdot 1^k = m \pmod{n}$$

## Security

The security of RSA relies on the difficulty of factoring $n$ to recover $p$ and $q$. With sufficiently large primes (e.g., 2048-bit $n$), factoring is computationally infeasible.

**Simple example:** Let $p = 5$, $q = 11$.
$n = 55$, $\phi(55) = 40$.
Choose $e = 3$ (since $\gcd(3, 40) = 1$).
$d \equiv 3^{-1} \pmod{40} = 27$ (since $3 \times 27 = 81 \equiv 1 \pmod{40}$).
Encrypt $m = 7$: $c = 7^3 = 343 \equiv 13 \pmod{55}$.
Decrypt $c = 13$: $m = 13^{27} \pmod{55} = 7$. ✓

## Theorem (textbook RSA decrypts correctly)

Let $p\ne q$ be primes, $n=pq$, $\varphi(n)=(p-1)(q-1)$, and let $e,d$ satisfy $ed\equiv1\pmod{\varphi(n)}$. Then for every integer $m$,
\[
(m^{e})^{d}\equiv m\pmod n .
\]

## Proof

Write $ed=1+k(p-1)(q-1)$ for some integer $k$. Work modulo $p$ and modulo $q$ separately.

If $p\nmid m$ then Fermat gives $m^{p-1}\equiv1\pmod p$, hence
\[
m^{ed}=m^{1+k(p-1)(q-1)}=m\cdot\bigl(m^{p-1}\bigr)^{k(q-1)}\equiv m\pmod p .
\]
If $p\mid m$ then both sides are $0$ modulo $p$, so the congruence still holds. The same argument modulo $q$ gives $m^{ed}\equiv m\pmod q$.

Since $p$ and $q$ are coprime, the Chinese remainder theorem upgrades the two congruences to $m^{ed}\equiv m\pmod{pq}$.

## Worked example

Encrypt the message $m=7$ with $p=5$, $q=11$.

**Step 1.** $n=55$ and $\varphi(n)=4\cdot10=40$.

**Step 2.** Choose $e=3$ and check $\gcd(3,40)=1$. Then $d=27$, because $3\cdot27=81=2\cdot40+1$.

**Step 3.** Encrypt: $c=m^{e}=7^{3}=343$, and $343=6\cdot55+13$, so $c=13$.

**Step 4.** Decrypt: $13^{27}\bmod55$. Successive squares: $13^{2}\equiv4$, $13^{4}\equiv16$, $13^{8}\equiv36$, $13^{16}\equiv31$. Since $27=16+8+2+1$, multiply: $31\cdot36\equiv16$, then $16\cdot4\equiv9$, then $9\cdot13\equiv7$.

**Answer.** $c=13$ and $m=7$ is recovered exactly.

**Check.** $13\not\equiv7\pmod{55}$, so the ciphertext genuinely differs from the message; the recovery used $d$, which requires the factorisation of $55$.

### Common mistake

Choosing $e$ that is not coprime to $\varphi(n)$. Then $d$ does not exist, and the "decryption" exponent silently fails: with $e=4$ and $\varphi(n)=40$ no inverse exists because $\gcd(4,40)=4$. The second classic error is publishing a small $n$ and believing that keeps the message secret — here $55$ factors in one step.
