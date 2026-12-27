# Rationale for 0009: a dictionary that updates itself

## Context

JMdict changes every day, and its licence asks sites that use it to update regularly. The scope reads that as at least once a month. The first load in production was on 2026-12-27, so that clock is running.

Spec 0008 already made a load safe and repeatable. What it left open is everything around it: today you download a file, upload it and call a private function, once a month, from memory. If you forget, nothing tells you.

Forces that shape the design:

- **The private network has no internet.** The function that can reach the database can't reach EDRDG, on purpose.
- **The operator function is powerful.** It creates accounts and repairs the database. AWS can allow a caller to use a function, but not only one of its actions.
- **The site costs about $14 a month**, with a budget email at $15.
- **One person runs it.** A failure must find you, because nobody is watching a screen.
- **The repository is public**, and so are the logs of its workflows.
- **Cards outlive their entries.** Spec 0008 settled that a load never changes a card.

## Options considered

### Option 1: a weekly workflow inside AWS

A timer starts Step Functions, which calls a download function outside the private network and then a load function inside it.

**Pros**:
- Internet access and database access stay in separate functions.
- Retries, history, a start by hand and one alarm come with the service.
- No fixed cost at this size.

**Cons**:
- The most parts to describe in Terraform, and a new service to learn.

### Option 2: a scheduled GitHub workflow

GitHub downloads the file, uploads it and calls the load.

**Pros**:
- Quick to build, with a button to start it and an email when it fails.

**Cons**:
- GitHub would need the right to change production data, which spec 0001 kept from it.
- The logs are public.
- From memory, GitHub pauses schedules in public repositories after 60 quiet days, which is exactly when nobody notices.

### Option 3: internet for the private network

One function downloads and loads, through a NAT gateway (a paid way out to the internet).

**Pros**:
- The simplest code: one function and one step.

**Cons**:
- From memory about $32 a month, more than twice the whole site.
- Every function in the network gets a way out, also the API.

### Option 4: improve the steps by hand

One script does today's steps, and an email reminds you each month.

**Pros**:
- Almost nothing to build or to run.

**Cons**:
- It still depends on you, your laptop and your AWS sign in. Once a month leaves no spare try.

## Rationale

Option 4 is the honest rival: one command a month is not much work. Option 1 wins because the duty never ends, and forgetting it is silent. It also keeps the two properties that spec 0001 paid for, a closed network and a deploy workflow that can't touch data. Options 2 and 3 each give up one of them. The price is more Terraform than the problem seems to deserve. For a project meant to teach AWS, that price is partly the point, but it is still a price.

Smaller decisions, each with the runner up:

- **Weekly.** A failed Monday or two stays inside the month. Runner up: twice a month, with half the database work.
- **Step Functions between the two steps.** The file's name, the retries and the result sit in one place. Runner up: the download function calls the load, with fewer parts but two places to look.
- **A function for the dictionary only.** The schedule can't reach the operator's other commands. Runner up: a database user of its own as well, which is tighter but adds a secret and rights to manage.
- **A daily age check.** The update alarm only sees runs that started. The age alarm sees the result, whatever the cause. This idea is called a dead man's switch: silence counts as bad news. An alarm alone can't look back 21 days (from memory, the limit is about 7), so something has to measure the age.
- **A refused file isn't tried again.** You chose three more tries for a failed step. A refusal is the exception I added: the same file gets the same answer, and each full try leaves about 200 MB of dead rows. Runner up: treat every error alike.
- **Skip an unchanged file.** It makes a repeated run cheap and harmless (idempotent, the same result however often it runs). The operator still loads it, for example after a changed label.
- **Check gzip in the download, and JMdict in the load.** A damaged download is worth a new try, and only the download step can fetch it again. The rules about words stay in one place.
- **Two programs in one image.** The deploy already builds it. `cmd/migrate` connects to the database as it starts, so the download needs its own program to run without one.
- **Count lost cards, change nothing.** The number tells you if linking cards again is ever worth building. The card context counts, because cards are its business.

What I couldn't confirm: you chose no web check, so the address of the file, the limits and prices of AWS, and GitHub's 60 days come from memory. The address and HTTPS matter most, which is why the build starts there.
