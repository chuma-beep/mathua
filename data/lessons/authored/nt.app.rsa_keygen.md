# RSA key generation

RSA builds a trapdoor from multiplication of two large primes. Publishing the product hides the factorisation, and the totient supplies the inverse exponent.

## The modulus

Choose distinct primes p and q and publish their product n. The modulus is public, and its factorisation is the secret.

## The totient

The totient of n is the product of one less than each prime. It counts the units modulo n and therefore the exponents invertible modulo it.

## The private exponent

The public exponent e is invertible modulo the totient. The private exponent d is its inverse, so exponentiation by d undoes exponentiation by e.

To check your understanding, multiply the primes, subtract one from each prime and invert e.

RSA security rests on the gap between multiplying two primes and factoring their product, and the totient is the bridge between the two exponents.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (key generation produces a working key pair)

Let $p\ne q$ be primes, $n=pq$, $\varphi(n)=(p-1)(q-1)$. Choose $e$ with $\gcd(e,\varphi(n))=1$ and let $d$ be its inverse modulo $\varphi(n)$. Then $(n,e)$ and $(n,d)$ are a valid RSA key pair: for every $m$ with $0\le m<n$,
\[
(m^{d})^{e}\equiv m\pmod n .
\]

## Proof

The hypothesis gives $ed\equiv1\pmod{\varphi(n)}$, say $ed=1+t(p-1)(q-1)$. Modulo $p$, if $p\nmid m$ then $m^{p-1}\equiv1$ by Fermat, so $m^{ed}=m(m^{p-1})^{t(q-1)}\equiv m$; if $p\mid m$ both sides vanish. The same holds modulo $q$, and the Chinese remainder theorem combines them.

## Worked example

Choose $p=11$, $q=17$, and encrypt $m=9$.

**Step 1.** $n=187$ and $\varphi(n)=10\cdot16=160$.

**Step 2.** Take $e=7$, coprime to $160$. Then $d=23$, because $7\cdot23=161=160+1$.

**Step 3.** Encrypt: $9^{7}\bmod187$. Successive squares give $9^{2}\equiv81$, $9^{4}\equiv16$ (as $6561=35\cdot187+16$). Hence $9^{7}\equiv16\cdot81\cdot9$. Now $81\cdot9=729\equiv168$ and $16\cdot168=2688\equiv70$.

**Step 4.** Decrypt: $70^{23}\bmod187$. Squares: $70^{2}\equiv38$, $70^{4}\equiv135$, $70^{8}\equiv86$, $70^{16}\equiv103$. With $23=16+4+2+1$: $103\cdot135\equiv67$, $67\cdot38\equiv115$, $115\cdot70\equiv9$.

**Answer.** $c=70$ and the plaintext $9$ returns exactly.

**Check.** $187=11\cdot17$ is a 3-digit modulus; anyone can factor it, which is why real RSA uses moduli of 2048 bits or more. The arithmetic, however, is the same.

### Common mistake

Publishing a modulus that is too small, or reusing the same $n$ for many users. Factoring $187$ takes two divisions, and once $p,q$ are known, $\varphi(n)$ and then $d$ follow immediately. A second classic error is a tiny $e$ with no padding, which allows a plaintext to be recovered by taking an integer $e$-th root.
