---
title: 'Open the replication path between the two Qumulo clusters (TCP 3712, versions)'
description: Open TCP port 3712 between the two Qumulo clusters in both directions and check their Qumulo Core versions, so a replication relationship the driver creates can connect.
type: howto
areas: [replication, provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 28/43 found; 2 link-only; 13 open
---

# Open the replication path between the two Qumulo clusters (TCP 3712, versions)

This page is for the Qumulo storage administrator and the network administrator who own the link between the two Qumulo clusters of a replication pair.
It shows which port to open, in which directions, and which Qumulo Core versions Qumulo allows to replicate.
For the terms, see the [glossary](../glossary.md).
The driver does not open the path for you.

## What the driver uses

- The driver tells the source Qumulo cluster to replicate to the address that the class names with `targetServer`.
- It sends that address with port 3712.
- The port is a fixed constant in the driver, not a class parameter.
- A [resync](../glossary.md#resync-and-reconnect-csi-addons-qumulo) on the Qumulo cluster that was the source, after the peer was promoted, asks the peer to reverse the relationship.
- In the reverse request the driver sends port 3712 and an address for the Qumulo cluster that is resynced.
- That address is the host of the resynced side's REST endpoint, not the other class's `targetServer`.
- The driver takes that REST endpoint from the class `apiUrl`, else from the endpoint recorded in the volume handle, else from the server in the volume handle.
- verify: that after a reverse the new source Qumulo cluster connects to that address on port 3712.
- When the peer refuses the reverse, the driver rebuilds the relationship from the peer only if the resync sets `force`.
- Without `force`, the driver refuses the resync with a failed-precondition error that says the rebuild would overwrite this copy.
- The rebuild deletes both ends of the relationship.
- The rebuild then creates a new relationship, which has a new relationship ID.
- The rebuild overwrites the copy on the Qumulo cluster that is resynced.
- The new relationship makes the peer the source and names the resynced Qumulo cluster as the target, with the same REST endpoint host as the reverse and port 3712.
- Either Qumulo cluster can therefore be the source, and the path must be open in both directions.
- The nodes of each Qumulo cluster must therefore also reach the host of the other side's REST endpoint on TCP 3712, unless that host is the same address as the `targetServer` that names it.

## What Qumulo says about the port

- Port 3712 over TCP is the replication port of a Qumulo cluster, for inbound connections and, by default, for outbound ones. [[Q6]](https://docs.qumulo.com/administrator-guide/network-configuration/required-ports.html "Qumulo: Required ports")
- Every node of the target Qumulo cluster listens on port 3712 for incoming replication connections. [[Q27]](https://docs.qumulo.com/administrator-guide/replicating-data/creating-managing-continuous-replication-relationship.html "Qumulo: Creating managing continuous replication relationship")
- If a source cannot reach a target on port 3712, Qumulo says to map an external IP address and port to the target's IP address and port. [[Q27]](https://docs.qumulo.com/administrator-guide/replicating-data/creating-managing-continuous-replication-relationship.html "Qumulo: Creating managing continuous replication relationship")
- With the driver, the mapped external port must be 3712, because the driver sends no other port.

## What Qumulo says about versions

- For Qumulo Core 6.0.0.x and higher, Qumulo clusters that run different versions can replicate with all quarterly and non-quarterly versions, up to eight quarters in the future. [[Q32]](https://docs.qumulo.com/administrator-guide/upgrading-qumulo-core/replication-version-requirements-upgrade-recommendations.html "Qumulo: Replication version requirements upgrade recommendations")
- From Qumulo Core 5.0.1 to 6.0.0, the limit is two quarterly versions in the past or the future. [[Q32]](https://docs.qumulo.com/administrator-guide/upgrading-qumulo-core/replication-version-requirements-upgrade-recommendations.html "Qumulo: Replication version requirements upgrade recommendations")
- Upgrading Qumulo Core while a replication job runs interrupts the job, and the job resumes when both Qumulo clusters can replicate again. [[Q32]](https://docs.qumulo.com/administrator-guide/upgrading-qumulo-core/replication-version-requirements-upgrade-recommendations.html "Qumulo: Replication version requirements upgrade recommendations")
- The driver reads the version of a Qumulo cluster only to prove that the REST API answered, so it adds no version rule of its own.
- Most entries in the privilege map of the driver record what Qumulo Core 7.9.2.2 named when a route was called without a privilege.
- The other entries in the privilege map come from the privilege table in the chart README.
- The chart README cross-checks its privilege table against the built-in roles on Qumulo Core 7.9.3.

## Steps

1. **Write down the two addresses.** For Acme, the primary Qumulo cluster is `qumulo-a.acme.example.com` and the DR Qumulo cluster is `qumulo-b.acme.example.com`.
   The class on the primary side sets `targetServer` to the DR name, and the class on the DR side sets it to the primary name.
   You should now see two names, one for each direction.

2. **Read the version of each Qumulo cluster.** The Qumulo REST API answers `GET /v1/version` without a credential, and the answer carries a `revision_id`.
   You should now see a `revision_id` for each Qumulo cluster.
   verify: that `revision_id` on an Acme Qumulo cluster names the Qumulo Core version, for example `Qumulo Core 7.9.3`.

3. **Check the two versions against Qumulo's rules.** Compare them with the rules in [[Q32]](https://docs.qumulo.com/administrator-guide/upgrading-qumulo-core/replication-version-requirements-upgrade-recommendations.html "Qumulo: Replication version requirements upgrade recommendations") above.
   You should now see that each Qumulo cluster is inside the other's range.

4. **Open TCP 3712 from the primary to the DR Qumulo cluster.** Allow the nodes of `qumulo-a.acme.example.com` to reach `qumulo-b.acme.example.com` on port 3712.
   If the class on the DR side sets `apiUrl` to a different host, allow the nodes of the primary to reach that host on port 3712 too.
   verify: how you test a TCP connection to port 3712 from a node of the Acme primary Qumulo cluster.

5. **Open TCP 3712 from the DR to the primary Qumulo cluster.** Allow the nodes of `qumulo-b.acme.example.com` to reach `qumulo-a.acme.example.com` on port 3712.
   If the class on the primary side sets `apiUrl` to a different host, allow the nodes of the DR Qumulo cluster to reach that host on port 3712 too.
   verify: the same test from a node of the Acme DR Qumulo cluster.

6. **Keep the REST endpoints reachable from the controller.** For a `targetServer` that is an IP address and a class with no `targetApiUrl`, the controller dials `https://<targetServer>:8000`.
   This is a different path from the one between the Qumulo clusters, and [[Q6]](https://docs.qumulo.com/administrator-guide/network-configuration/required-ports.html "Qumulo: Required ports") lists port 8000 as the Qumulo REST API.
   verify: from the Kubernetes cluster, a request to each REST endpoint succeeds.

7. **Create a first relationship to prove the path.** Follow [Confirm protection is working](../site-failure/dr6-confirm-protection-is-working.md).
   verify: which state the relationship end reports when the source cannot reach the target on port 3712, and what the controller log says.

## Name or address as the target

- `targetServer` is a bare host name or an IPv4 address.
- The source Qumulo cluster connects to the target, so it is the one that must resolve a host name. [[Q27]](https://docs.qumulo.com/administrator-guide/replicating-data/creating-managing-continuous-replication-relationship.html "Qumulo: Creating managing continuous replication relationship")
- The driver refuses an IPv6 address as `targetServer`.
- A `targetServer` that is a DNS name also needs `targetApiUrl` in the same class.
- After a reverse, the address the driver sends for the resynced side is the host of that side's REST endpoint, not this `targetServer`, so that host must also resolve on the other Qumulo cluster.
- verify: that a Qumulo cluster accepts a DNS name as the target address of a relationship; Qumulo's web UI steps in [[Q27]](https://docs.qumulo.com/administrator-guide/replicating-data/creating-managing-continuous-replication-relationship.html "Qumulo: Creating managing continuous replication relationship") name an IP address of a node on the target Qumulo cluster.

## Where to go next

- [Add the five replication privileges on both Qumulo clusters](qp2-add-the-five-replication-privileges-on.md)
- [Create one replication class per direction](../site-failure/dr3-create-one-replication-class-per-direction.md)
