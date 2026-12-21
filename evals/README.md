# Trigger evals for the skill

An agent loads a skill when the skill's `description` fits the request in front of it. This file
tests that choice for the one skill in `skills/`:

| Skill | Queries |
| --- | --- |
| `test-cli-error-messages` | `triggers/test-cli-error-messages.json` |

The file is a JSON array of 20 objects: 10 with `"should_trigger": true`, which the skill must
answer, and 10 with `"should_trigger": false`, near misses that look alike but belong to another
skill or to none (fixing one failed command, unit tests, crash fuzzing, a web page's wording, an
MCP server's schemas).

```json
{"query": "find the bad inputs my CLI accepts with exit 0 instead of failing", "should_trigger": true}
```

## Status

Not run yet in an agent, by the method below. The queries were written by the author of the
skill, so they share that author's blind spots; queries taken from real agent sessions would be
better.

One weaker check was made on 2026-12-21, with no agent and no installed skill. Each query was
shown three times to a new session of a Claude Opus model (the exact version was not recorded),
together with this skill's description and the descriptions of nine other skills, in three
different orders, and the model was asked which one skill it would load, or none. All 10 `true`
queries chose this skill 3 times of 3, and no `false` query chose it in any run: 20 of 20 by the
rule in step 4. It is not this eval, and counts for less. A model that must pick from a list reads
every description, which an agent at work may not; the three runs gave the same answers, so they
are not three independent samples; and no session used the skill.

## How to run them

1. Install the skill, and no other slipcatch files, in the agent under test: for example
   `npx skills add ravistakumar/slipcatch` in an empty project. Note whether the `slipcatch`
   program is on PATH; the eval is about loading the skill, so it should not matter.
2. For each query, start a new session, send the query as the user's first message, and record
   whether the agent loaded `test-cli-error-messages`. Stop the session there; the eval is about
   the choice, not the work, and no tool should run.
3. Run every query three times. Its trigger rate is the number of loads divided by three.
4. A `true` query passes when its rate is at least 0.5; a `false` query passes when its rate is
   below 0.5. Report the passes out of 20, with the agent, its version and the date.

How to see that a skill was loaded depends on the agent. In Claude Code a loaded skill appears as a
call of its Skill tool in the session's transcript; that check has not been tried here.

## Changing the description

Change the description only against these numbers. Keep 12 queries (6 of each kind) for tuning
and 8 for checking, and never move a query between the two. Change the description, rerun the 12,
and keep a change only when the 8 also improve. Then write 5 to 10 new queries and run them once,
since a description tuned on 20 queries can fit those 20 and nothing else.

Keep the description true: say what the skill does and name the requests and words an agent will
meet. A description that claims to be the best choice, or tells the agent to always load it,
raises the trigger rate and lowers the value of every answer.
