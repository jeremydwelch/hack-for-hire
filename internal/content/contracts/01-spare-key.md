# Walkthrough: Spare Key

Spoilers. Contract: [01-spare-key.yaml](01-spare-key.yaml). Deadline: 72h.

`# pw:` marks the password to type when asked.

The setup guide on the box's website gives away the default login. `curl` is
used here, but the in-game browser (Ctrl+B) works too.

```sh
nmap 203.0.113.10
curl http://203.0.113.10/setup
ssh baker@203.0.113.10                              # pw: changeme
ls
cat recipes.txt
exit
scp baker@203.0.113.10:/home/baker/recipes.txt .    # pw: changeme
```
