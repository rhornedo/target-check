# Target Check

Open [the browser tool](https://rhornedo.github.io/target-check/policy/) to check whether two targets are comparable. Edit a definition to try your own case. The second section contains the paired English and Spanish policy experiment. The browser data are a snapshot of the recorded run. The tests check the pairing and the displayed responses.

## Did Chile raise its renewable electricity target by 30 points?

The short answer is that the two figures do not establish that change. The 2015 policy sets a minimum of 70% renewable electricity for 2050. The 2022 update allows renewables **or** zero-emission sources to supply 100% of electricity generation in 2050. The latter passage leaves the renewable share within that total unspecified.

This offline pilot gives a policy analyst an auditable way to spot that error before publishing a comparison. It covers six statements in three Spanish-language documents from Chile’s Ministry of Energy. All six describe targets. Actual generation, compliance and forecasts fall outside the study.

## Check the source passages

| Document and locator | Statements used |
| --- | --- |
| [Energía 2050, 2015](https://www.energia.gob.cl/sites/default/files/energia_2050_-_politica_energetica_de_chile.pdf#page=111), Annex 1, guideline 21, printed p. 109 | Renewable generation ≥70% in 2050. |
| [Energy sector mitigation plan, 2017](https://www.energia.gob.cl/sites/default/files/plan_de_mitigacion_sector_energia.pdf#page=35), §3.3, box 3.1, renewable energy and fuel mix | Renewable generation >60% in 2035 and ≥70% in 2050. Low-emission fuels ≥65% of the fuel mix in 2050. The box credits the 2015 policy. |
| [National energy policy update, 2022](https://www.energia.gob.cl/sites/default/files/documentos/pen_2050_-_actualizado_marzo_2022_0.pdf#page=25), first purpose, M3, printed p. 25 | Renewables at 80% of generation in 2030. Renewables or zero-emission sources at 100% in 2050. |

The dataset uses the full wording of M3. Its shorter indicator label mentions renewables alone, so reading just the label would miss the broader 2050 scope. The Ministry’s printed page numbers can differ from a viewer’s PDF page count. Use the section and target identifiers to locate the passages.

## Run the comparison

Use Python 3.9 or later in this folder. No packages, API credentials or network requests are needed.

```sh
python3 -B -m unittest -v
python3 -B compare.py > report.json
```

The report enumerates all 15 distinct pairs. Exactly one passes every check. The 2017 plan repeats the 2015 renewable floor for 2050, giving **0 percentage points** difference. This is one target repeated in two documents. Its repetition provides no independent evidence of progress.

Each record in `evidence.json` includes a Spanish paraphrase, an English reading and a locator. The records were prepared with AI assistance against indexed Ministry document text. Independent review is pending. The validator reads structured fields, with no automatic extraction, model evaluation or implied government endorsement.

## Rules and limits

The category, denominator, target year and qualifier must all match. The symbol = marks a stated percentage without an explicit minimum. It says nothing about legal enforceability. A qualifying pair receives the right-hand target minus the left in percentage points. Other pairs carry a null difference and every reason for withholding the calculation.

The rule deliberately favours a review over an easy subtraction. Two different milestones may still describe a useful pathway. Two targets expressed with different qualifications may warrant discussion. Neither comparison, on its own, supports a numerical claim about the revision of a like-for-like target. The small sample was selected to demonstrate those distinctions and does not estimate how often they occur.

## Paired language model experiment

The browser app also offers a separate, recorded run. In each of six cases a paraphrase in Spanish is paired with a supported English statement and a deliberately changed one. Reference decisions are provisional. The two prompts, constraints and sampling settings are in evaluate.py. The first prompt agreed on 10/12 with two false rejections. The second agreed on 8/12 with four false approvals. Each comparison uses the same model. These are paired examples with shared sources, too few for general performance claims. The constrained output is a classification, and neither setting verifies the underlying PDF.

Inspect audit.json without installing anything. To repeat the run use Python 3.11+, llama.cpp b13839 and the Qwen2.5-0.5B-Instruct Q4_0 weights matching the SHA-256 in evaluate.py. The script starts a temporary loopback-only CPU server. Download those two dependencies separately. Hardware and inference versions can affect outputs.

```sh
python3 -B evaluate.py --model /path/to/model.gguf --server /path/to/llama-server
```

The online tool uses only the recorded responses. Custom comparisons use the explicit rules in the browser. No model or document is uploaded.
