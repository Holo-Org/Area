# AREA

An automation product in which a user connects services so that an event in one triggers tasks in others.

## Language

**Account**:
The user's identity within AREA, which owns their workflows.
_Avoid_: Profile

**Confirmed address**:
An e-mail address whose holder has proved they read it, by typing back a code AREA sent there. AREA confirms
every address itself, whatever a sign-in provider says about it.
_Avoid_: Verified address, which is what a provider claims

**Unconfirmed account**:
An account whose address is not confirmed yet. It can be signed in to and read, but it cannot create or
activate a workflow nor connect a service.
_Avoid_: Pending account, inactive account

**External identity**:
A person as known to one sign-in provider, linked to exactly one account. It is not an e-mail address, and it
grants AREA no access to the user's data in a service.
_Avoid_: Social account, connected account

**Linking**:
Attaching an external identity to an account, at the request of that account's owner.
_Avoid_: Merging, which would combine two accounts

**Connection**:
The permission an account holds to act on one external account at one provider, so that its workflows run
while the owner is away. It is not an external identity, which only signs a person in.
_Avoid_: Connected account, which reads as an external identity; credentials, which are what it holds

**Subscription**:
An account's setup for one service: everything that service needs before a workflow can use it. It is not a
connection, which some services do not need.
_Avoid_: Plan or paid subscription, which AREA does not have

**Suspended workflow**:
An enabled workflow that does not run because a connection it needs is broken or was disconnected. The
owner's choice to enable it stands, and it runs again once the connection is back.
_Avoid_: Disabled workflow, which is the owner's choice; paused workflow

**Owner**:
The person whose account owns a workflow. A workflow that pings someone pings its owner, and acts on the
services its owner connected.
_Avoid_: Creator, author

**Persona**:
A described kind of potential user of AREA, grounded in demand seen in public automation catalogues, not in
the team that builds the product. It exists to ground use cases.
_Avoid_: User type, customer segment

**Use case**:
A recurring task a persona does by hand today and where a workflow would save them time or effort, written
down with its Action, reactions, condition and the reason it saves that time.
_Avoid_: Scenario, user story

**Operator**:
Whoever hosts and maintains an instance of AREA: puts releases on it, backs it up, keeps its secrets and
watches its health. The team is the operator of its own instance, and so is anyone who runs the product
themselves. It is not a persona, and an additional feature that serves no persona must serve the operator.
_Avoid_: Administrator, which is a support role inside the product; ops

**Service**:
An outside product AREA can watch or act in, such as GitHub or Discord, with the Actions and REActions it
offers.
_Avoid_: Provider, which is who grants a connection and may cover several services; integration

**Provider**:
Who holds a person's outside account, such as Google, and so grants a connection to it or signs the person in.
One provider may offer several services, such as Drive and YouTube, and one connection can serve them all.
_Avoid_: Service, which is the product AREA watches or acts in

**Action**:
A kind of thing happening in a service that a workflow waits for, such as a review requested on a pull
request.
_Avoid_: Trigger; event, which also names a service's own event feeds and webhook deliveries

**REAction**:
A kind of task a workflow performs in a service, such as posting a message in a channel.
_Avoid_: Task, which also names what a to-do service holds

**Parameter**:
A setting an Action or a REAction asks the owner of a workflow for.
_Avoid_: Field, argument

**Destination**:
A parameter that decides where AREA sends content, such as a channel or a folder. It is always chosen by the
owner, never taken from what happened in a service.
_Avoid_: Target, which also names the object a REAction changes

**Catalogue**:
The server's description of every service with its Actions and REActions, from which the clients build what
they offer.
_Avoid_: `about.json`, which is a file one additional feature names

**Occurrence**:
One happening of an Action, identified the way that Action defines, such as one review request of one
reviewer on one pull request. Requesting the same review again is a new occurrence. A workflow starts at
most once for each occurrence, however many times it is read.
_Avoid_: Event, for the same reason as above

**Hook**:
What watches a service for one workflow's Action and starts that workflow once for each new occurrence. It
belongs to exactly one workflow, and only sees occurrences from after it was created.
_Avoid_: Connector, which is what AREA knows of one service as a whole; trigger; listener

**Cursor**:
How far a hook has read in a service's history. Only the service it comes from can interpret it, and it can
expire.
_Avoid_: Offset, checkpoint

**Webhook**:
A service's notice that something changed. AREA takes it only as a reason for a hook to read the service
sooner, never as an occurrence itself.
_Avoid_: Callback, push event

**Run**:
One walk of a workflow's nodes, started by one occurrence. It ends succeeded, failed when a service did not
do what a reaction asked, or stopped when a value a reaction needs is missing. A stopped run is never retried.
_Avoid_: Execution

**Key path**:
A reference, in a node's settings, to a value an earlier node on the same path published in this run, such as
`{{ trigger.title }}`. It is missing when that node did not publish the value. A key path marked optional
stands for nothing when its value is missing; any other one stops the run.
_Avoid_: Variable, placeholder, which suggest something to evaluate

**Condition**:
The node that sends a run down one of two branches. It holds one to ten comparisons, and either all of them
or any of them must hold.
_Avoid_: Filter, rule

**Comparison**:
One test in a condition. It names a key path, what to check, and usually a value the user typed. On a missing
value, only "is absent" and the "does not…" comparisons hold.
_Avoid_: Criterion, operator

**Branch**:
One of the two paths a condition sends a run down. A branch ends the workflow without joining the other one,
and it may hold no reaction, as long as the other branch holds one.
_Avoid_: Path, which also names the chain of nodes before the condition

**Release**:
A numbered version of the whole product, made from one commit, that names exactly what it puts on the host.
Any release can be put back later.
_Avoid_: Build, deploy

**Release closure**:
Everything a release runs on the host, built once and published, so that the host only fetches it.
_Avoid_: Image, which serves only those who run the product with Docker

**Host**:
The machine the product is deployed to and serves its users from. It never builds anything itself.
_Avoid_: Server, which is the AREA application; target; VPS

**Post-deployment check**:
The test, run once a release is put on the host, that the product answers as that release. It decides
whether the release stays or the previous one comes back. It does not depend on the health checks.
_Avoid_: Health check, smoke test

**Rollback**:
The previous release coming back on its own, because a post-deployment check failed.
_Avoid_: Redeploy, revert

**Redeploy**:
A person putting back an earlier release of their choice, whenever it was made.
_Avoid_: Rollback, revert

**Defence**:
One of the three presentations where the jury judges the project: Plan, MVP and Final.
_Avoid_: Case, which is the written argument for one decision; review, which is a pull request's

**Case**:
The written argument that a decision the project rests on should stand against its alternatives, backed by
evidence the team produced. A case may conclude that the decision is overturned.
_Avoid_: Defence, which is the presentation; justification; ADR, which is the record written from a case

**Feature lead**:
The member who answers for an additional feature at the defences. Other members may build parts of it.
_Avoid_: Owner, which is the owner of a workflow; feature owner

**Feature partner**:
The second member on an additional feature worth 2 points or more, who builds part of it so that the
feature never rests on one person.
_Avoid_: Co-lead, which suggests an equal share of the defence; backup, which is SYS-BACKUP

**Chain**:
A sequence of tasks, each waiting on the one before, that one member can carry to its end without waiting
on another chain.
_Avoid_: Thread, kept for concurrency in the product

**Pinned task**:
A task only one named member does: the work behind the architectural decision they defend, or a change to
the Nix files, which only P4 touches. Any other task goes to whoever is free.
_Avoid_: Assigned task, which any task becomes once someone takes it

**Coding agent**:
An AI tool that takes a ticket or a request and drafts a change for a member. The member who pushes the
change is its author and answers for it, whatever tool drafted it.
_Avoid_: Bot, which is the Discord application AREA posts with; AI, which reads as a feature of the product

**Unit test**:
A test of one server package or one client module on its own, with no database and no network.
_Avoid_: Integration test, since integrations are the services AREA connects to

**Store test**:
A test of the data-access layer against a real PostgreSQL started for the test alone, such as two workers
recording the same occurrence at once.
_Avoid_: Integration test, for the same reason; database test, which suggests testing PostgreSQL itself

**Functional test**:
A test of the running server through its GraphQL API and its plain HTTP routes, on a real PostgreSQL, with
every outside service replaced by a fake.
_Avoid_: End-to-end test, which suggests the clients and real services too; API test
