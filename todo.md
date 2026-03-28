# DistBot - Discord Bot for creating distributed execution environments

## Network Topology

Single Tailnet with microsegmentation, where the discordbot host server is able to see all computers to allow for healthchecks

## Commands

* **/create_group** group_name
  * Creates a text channel - process updates, further commands
  * Accessible only to members of the specific group (role-based)
  * Creates a voice channel 
* **join** group_name
  * cannot join 2 groups at once
* **leave** 

## Security

constrain access to the bot:
* Accepts commands only from SRC server
* Group creator has to accept join requests 
* Cooldown and spam detection for all commands

### idle groups

Create a function executed by `npm run idle_kill`.
* It should check if any group has been idle for *X* amount of time

**Idle**:
* Machines of all members are unreachable by the server 


## ToDo

### DistBot

### DistClient

[] - installation pipeline
[] - github release pipeline 
[] - modular structure
  [] - main loop
  [] - tailscale interface
  [] - gRPC interface
  [] - executor interface *optional*