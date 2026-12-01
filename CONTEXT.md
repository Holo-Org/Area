# AREA

An automation product in which a user connects services so that an event in one triggers tasks in others.

## Language

**Account**:
The user's identity within AREA, which owns their workflows.
_Avoid_: Profile

**External identity**:
A person as known to one sign-in provider, linked to exactly one account. It is not an e-mail address, and it
grants AREA no access to the user's data in a service.
_Avoid_: Social account, connected account

**Linking**:
Attaching an external identity to an account, at the request of that account's owner.
_Avoid_: Merging, which would combine two accounts
