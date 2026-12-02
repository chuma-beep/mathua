# Federated learning

Federated learning trains a shared model across clients that keep their data local. Clients compute updates, and a server aggregates them.

## The round

Each round selects a subset of clients, sends the model and collects updates. The number of rounds sets the communication cost.

## Averaging

The server averages client updates, often weighted by sample count. A weighted average reduces to the pooled gradient when clients are honest.

## The heterogeneity

Client distributions differ, so their gradients point in different directions. That disagreement slows convergence relative to independent and identical data.

To check your understanding, select clients, weight by samples and measure the disagreement.

Federated learning moves computation to the data instead of the data to the model.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (federated averaging communicates models, not data)

FedAvg runs local SGD on each client and averages the resulting weights, $w\leftarrow\sum_k\frac{n_k}{n}w_k$; with identical initialisation and one local step it equals a large-batch gradient step, and with more local steps it approximates a different objective whose fixed point can differ under non-IID data.

## Proof

Averaging the post-update weights is linear, so with one local step the average equals the global weight minus the learning rate times the average gradient, which is the minibatch gradient. With several local steps each client follows its own trajectory, and the average then depends on the disagreement between client objectives, which is the client-drift term that makes convergence slower for heterogeneous data.

## Worked example

**Step 1.** Two clients with 100 and 300 examples, local weights differing by 0.1.
**Step 2.** The weighted average weights the first by $0.25$ and the second by $0.75$.
**Step 3.** The aggregate moves three quarters of the way toward the larger client.

**Answer.** weighted average with coefficients $0.25$ and $0.75$.

**Check.** With equal client sizes the coefficients are $0.5$ each, which is the unweighted mean and can over-represent a client with little data.

### Common mistake

averaging client updates with equal weights when the client data sizes differ; the global model then reflects the client count rather than the data.
