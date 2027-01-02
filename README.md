<p style="text-align:center;" align="center"><a href="https://meshery.io"><picture align="center">
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/meshery/meshery/master/.github/assets/images/meshery/meshery-logo-dark-text-side.svg"  width="70%" align="center" style="margin-bottom:20px;">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/meshery/meshery/master/.github/assets/images/meshery/meshery-logo-light-text-side.svg" width="70%" align="center" style="margin-bottom:20px;">
  <img alt="Shows an illustrated light mode meshery logo in light color mode and a dark mode meshery logo dark color mode." src="https://raw.githubusercontent.com/meshery/meshery/master/.github/assets/images/meshery/meshery-logo-tag-light-text-side.png" width="70%" align="center" style="margin-bottom:20px;">
</picture></a><br /><br /></p>

# Meshery Adapter for Network Service Mesh

[![Docker Pulls](https://img.shields.io/docker/pulls/meshery/meshery-nsm.svg)](https://hub.docker.com/r/meshery/meshery-nsm)
[![Go Report Card](https://goreportcard.com/badge/github.com/meshery-extensions/meshery-nsm)](https://goreportcard.com/report/github.com/meshery-extensions/meshery-nsm)
[![Build Status](https://github.com/meshery/meshery-nsm/workflows/Meshery%20NSM/badge.svg)](https://github.com/meshery/meshery-nsm/actions)
[![GitHub](https://img.shields.io/github/license/meshery/meshery-nsm.svg)](LICENSE)
[![GitHub issues by-label](https://img.shields.io/github/issues/meshery/meshery-nsm/help%20wanted.svg)](https://github.com/issues?q=is%3Aopen%20is%3Aissue%20archived%3Afalse%20(org%3Ameshery%20OR%20org%3Aservice-mesh-performance%20OR%20org%3Aservice-mesh-patterns%20OR%20org%3Ameshery-extensions)%20label%3A%22help%20wanted%22)
[![Website](https://img.shields.io/website/https/meshery.io/meshery.svg)](https://meshery.io/)
[![Twitter Follow](https://img.shields.io/twitter/follow/mesheryio.svg?label=Follow&style=social)](https://twitter.com/intent/follow?screen_name=mesheryio)
[![Slack](https://img.shields.io/badge/Slack-@meshery.svg?logo=slack)](http://slack.meshery.io)
[![CII Best Practices](https://bestpractices.coreinfrastructure.org/projects/3564/badge)](https://bestpractices.coreinfrastructure.org/projects/3564)
[![support: community](https://img.shields.io/badge/support-community-003b9f)](https://github.com/meshery/meshery/blob/master/GOVERNANCE.md#extensions-githubcommeshery-extensions)

## About the NSM Adapter

The Meshery Adapter for Network Service Mesh is a gRPC adapter that enables Meshery to manage [Network Service Mesh (NSM)](https://networkservicemesh.io/) deployments. Meshery Server communicates with the adapter over gRPC on port `10004`.

The adapter supports the following operations:

- **Lifecycle management:** install and uninstall Network Service Mesh. The adapter offers the latest NSM releases as installable versions.
- **NSM sample applications:** deploy and remove the ICMP Responder, VPP ICMP Responder, and VPN sample applications, which demonstrate how Network Service Mesh connects clients to network services over virtual wires (vWires).
- **Common sample applications:** deploy and remove the BookInfo, HTTPBin, ImageHub, and EmojiVoto sample applications.
- **Custom operations:** apply and remove user-supplied Kubernetes manifests.
- **SMI conformance:** run the Service Mesh Interface (SMI) conformance test.

For adapter details, sample application walkthroughs, and verification steps, see the [Meshery Adapter for Network Service Mesh documentation](https://docs.meshery.io/extensions/adapters/nsm/).

### Running the adapter locally

Run the adapter directly with Go:

```bash
make run
```

Or build and run it as a container, publishing the adapter's gRPC port:

```bash
make docker
make docker-run
```

Set `DEBUG=true` to enable debug logging (the `make run` and `make docker-run` targets already do this).

<p style="clear:both;">
<h2><a href="https://meshery.io/">Meshery</a></h2>
<a href="https://meshery.io"><img src="img/readme/meshery-logo.svg"
style="margin:10px;" width="125px" 
alt="Meshery - the Cloud Native Manager" align="left" /></a>
A self-service engineering platform, <a href="https://meshery.io">Meshery</a>, is the open source, cloud native manager that enables the design and management of all Kubernetes-based infrastructure and applications (multi-cloud). Among other features, As an extensible platform, Meshery offers visual and collaborative GitOps, freeing you from the chains of YAML while managing Kubernetes multi-cluster deployments.
<br /><br /><p align="center"><i>If you’re using Meshery or if you like the project, please <a href="https://github.com/meshery/meshery/stargazers">★</a> star this repository to show your support! 🤩</i></p>
</p>

<p style="clear:both;">
<h2><a name="contributing"></a><a name="community"></a> <a href="http://slack.meshery.io">Community</a> and <a href="https://docs.meshery.io/project/contributing">Contributing</a></h2>
Our projects are community-built and welcome collaboration. 👍 Be sure to see the <a href="https://docs.meshery.io/project/community#getting-involved-in-the-community">Meshery Community Welcome Guide</a> for a tour of resources available to you and jump into our <a href="http://slack.meshery.io">Slack</a>! Contributors are expected to adhere to the <a href="https://github.com/cncf/foundation/blob/master/code-of-conduct.md">CNCF Code of Conduct</a>.

<a href="https://slack.meshery.io">

<picture align="right">
  <source media="(prefers-color-scheme: dark)" srcset="img\readme\slack-dark-128.png"  width="110px" align="right" style="margin-left:10px;margin-top:10px;">
  <source media="(prefers-color-scheme: light)" srcset="img\readme\slack-128.png" width="110px" align="right" style="margin-left:10px;padding-top:5px;">
  <img alt="Shows an illustrated light mode meshery logo in light color mode and a dark mode meshery logo dark color mode." src="img\readme\slack-128.png" width="110px" align="right" style="margin-left:10px;padding-top:13px;">
</picture>
</a>

<a href="https://meshery.io/community"><img alt="Meshery Cloud Native Community" src="img/readme/community.svg" style="margin-right:8px;padding-top:5px;" width="140px" align="left" /></a>

<p>
✔️ <em><strong>Join</strong></em> any or all of the weekly meetings on <a href="https://meshery.io/calendar">community calendar</a>.<br />
✔️ <em><strong>Watch</strong></em> community <a href="https://www.youtube.com/@mesheryio?sub_confirmation=1">meeting recordings</a>.<br />
✔️ <em>Fill-in</em> a <a href="https://meshery.io/newcomers">community member form</a> to gain access to community resources.<br />
✔️ <em><strong>Discuss</strong></em> in the <a href="https://discuss.meshery.io">Community Forum</a>.<br />
</p>
<p align="center">
<i>Not sure where to start?</i> Grab an open issue with the <a href="https://github.com/issues?q=is%3Aopen%20is%3Aissue%20archived%3Afalse%20(org%3Ameshery%20OR%20org%3Aservice-mesh-performance%20OR%20org%3Aservice-mesh-patterns%20OR%20org%3Ameshery-extensions)%20label%3A%22help%20wanted%22">help-wanted label</a>.
</p>

**License**

This repository and site are available as open source under the terms of the [Apache 2.0 License](https://opensource.org/licenses/Apache-2.0).
