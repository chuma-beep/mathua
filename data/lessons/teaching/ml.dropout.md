# Dropout Regularization

**Dropout:** During training, zero each activation independently with probability $p$, and scale survivors by $1/(1-p)$ (inverted dropout) to keep expectations fixed. At test time dropout is off and all units stay on.

## Worked: one dropout mask

Take a layer of 100 units with $p = 0.5$:
1. Each unit survives with probability $1 - p = 0.5$, so about 50 stay active per forward pass.
2. Scale survivors by $1/(1-0.5) = 2$: a unit outputting 3 contributes 6 when kept, 0 when dropped, expectation stays 3 either way.
3. At test time all 100 units run unscaled, averaging the subnetworks seen in training.

So inverted dropout keeps train and test expectations matched: the network never sees a scale shift at deployment.

## Worked: counting the ensemble

Take $n$ units with independent masks:
1. Each unit is on or off: 2 states per unit, $2^n$ possible masks total.
2. With $n = 100$ that is $2^{100}$ subnetworks sharing weights, far more than could ever train separately.
3. Each training step samples one mask and updates only its active weights, so every subnetwork gets some training.

So dropout trains an enormous weight-shared ensemble cheaply, and the test-time full network approximates its average.

## When dropout hurts

Dropout noise helps large networks but starves small ones: a 10-unit layer at $p = 0.5$ keeps 5 units and may never form stable features. Use it where capacity is ample; skip it (or lower $p$) on tiny layers and at test time, always.

## Theorem (dropout is an ensemble of thinned networks)

During training each unit is kept with probability $q$ and its output scaled by $1/q$ (inverted dropout); at test time no units are dropped, and the expectation of the training output equals the test output, so the scaling removes the need for a test-time correction.

## Proof

A unit's output is $r\,a/q$ with $r\sim\mathrm{Bernoulli}(q)$, whose expectation is $a$. Because the expectation is linear and each layer's expected output is its full output, the test-time network computes the expected activation, which is why the scaling must be applied during training rather than at test. Dropping different units per example prevents co-adaptation and acts like training an exponential number of thinned subnetworks with shared weights.

## Worked example

**Step 1.** Keep probability $q=0.8$, so the scale is $1.25$.
**Step 2.** An activation of $2$ becomes $2.5$ when kept and $0$ when dropped.
**Step 3.** The mean over many draws is $0.8\cdot2.5=2$, matching the test-time value.

**Answer.** training scale $1.25$, expected output $2$.

**Check.** Without the scale the training mean would be $1.6$ and the test behaviour would shift by $20\%$ at every layer.

### Common mistake

applying dropout at inference time; the predictions then become random, which is the opposite of the ensemble averaging the method relies on.
