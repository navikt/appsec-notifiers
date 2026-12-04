package secadvnotifier

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/navikt/appsec-notifiers/internal/github"
)

func TestGitHubReplyDeserialization(t *testing.T) {
	var reply []github.SecAdvResponse
	if err := json.Unmarshal([]byte(ghApiReply), &reply); err != nil {
		t.Fail()
	}
	fmt.Printf("%v\n", reply)
}

var ghApiReply = `
[
{
  "ghsa_id": "GHSA-99aa-1234-4ab2",
  "cve_id": null,
  "url": "https://api.github.com/repos/navikt/repoet/security-advisories/GHSA-99aa-1234-4ab2",
  "html_url": "https://github.com/navikt/repoet/security/advisories/GHSA-99aa-1234-4ab2",
  "summary": "Alt er feil",
  "description": "Noen må gå, dette er særdeles skandaløst",
	"severity": "critical",
	"author": {
	"login": "tittentei123",
	"id": 123456778,
	"node_id": "ABCD123",
	"avatar_url": "https://avatars.githubusercontent.com/u/123456778?v=4",
	"gravatar_id": "12345",
	"url": "https://api.github.com/users/tittentei123",
	"html_url": "https://github.com/tittentei123",
	"followers_url": "https://api.github.com/users/tittentei123/followers",
	"following_url": "https://api.github.com/users/tittentei123/following{/other_user}",
	"gists_url": "https://api.github.com/users/tittentei123/gists{/gist_id}",
	"starred_url": "https://api.github.com/users/tittentei123/starred{/owner}{/repo}",
	"subscriptions_url": "https://api.github.com/users/tittentei123/subscriptions",
	"organizations_url": "https://api.github.com/users/tittentei123/orgs",
	"repos_url": "https://api.github.com/users/tittentei123/repos",
	"events_url": "https://api.github.com/users/tittentei123/events{/privacy}",
	"received_events_url": "https://api.github.com/users/tittentei123/received_events",
	"type": "User",
	"user_view_type": "public",
	"site_admin": false
	},
	"publisher": null,
	"identifiers": [
	{
	"value": "GHSA-99aa-1234-4ab2",
	"type": "GHSA"
	}
	],
	"state": "closed",
	"created_at": "2026-11-24T01:24:39Z",
	"updated_at": "2026-12-01T13:49:25Z",
	"published_at": null,
	"closed_at": "2026-12-01T13:49:25Z",
	"withdrawn_at": null,
	"submission": {
	"accepted": true
	},
	"vulnerabilities": [
	{
	"package": {
	"ecosystem": "",
	"name": ""
	},
	"vulnerable_version_range": "",
	"patched_versions": "",
	"vulnerable_functions": []
	}
	],
	"cvss_severities": {
	"cvss_v3": {
	"vector_string": "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:N/A:H",
	"score": 5.0
	},
	"cvss_v4": {
	"vector_string": null,
	"score": null
	}
	},
	"cwes": [
	{
	"cwe_id": "CWE-200",
	"name": "Exposure of Sensitive Information to an Unauthorized Actor"
	}
	],
	"cwe_ids": [
	"CWE-200"
	],
	"credits": [
	{
	"login": "tittentei123",
	"type": "reporter"
	}
	],
	"credits_detailed": [
	{
	"user": {
	"login": "tittentei123",
	"id": 12345,
	"node_id": "12345",
	"avatar_url": "https://avatars.githubusercontent.com/u/1234?v=4",
	"gravatar_id": "",
	"url": "https://api.github.com/users/tittentei123",
	"html_url": "https://github.com/tittentei123",
	"followers_url": "https://api.github.com/users/tittentei123/followers",
	"following_url": "https://api.github.com/users/tittentei123/following{/other_user}",
	"gists_url": "https://api.github.com/users/tittentei123/gists{/gist_id}",
	"starred_url": "https://api.github.com/users/tittentei123/starred{/owner}{/repo}",
	"subscriptions_url": "https://api.github.com/users/tittentei123/subscriptions",
	"organizations_url": "https://api.github.com/users/tittentei123/orgs",
	"repos_url": "https://api.github.com/users/tittentei123/repos",
	"events_url": "https://api.github.com/users/tittentei123/events{/privacy}",
	"received_events_url": "https://api.github.com/users/tittentei123/received_events",
	"type": "User",
	"user_view_type": "public",
	"site_admin": false
	},
	"type": "reporter",
	"state": "accepted"
	}
	],
	"collaborating_users": [
	{
	"login": "tittentei123",
	"id": 12345,
	"node_id": "12345",
	"avatar_url": "https://avatars.githubusercontent.com/u/12345?v=4",
	"gravatar_id": "",
	"url": "https://api.github.com/users/tittentei123",
	"html_url": "https://github.com/tittentei123",
	"followers_url": "https://api.github.com/users/tittentei123/followers",
	"following_url": "https://api.github.com/users/tittentei123/following{/other_user}",
	"gists_url": "https://api.github.com/users/tittentei123/gists{/gist_id}",
	"starred_url": "https://api.github.com/users/tittentei123/starred{/owner}{/repo}",
	"subscriptions_url": "https://api.github.com/users/tittentei123/subscriptions",
	"organizations_url": "https://api.github.com/users/tittentei123/orgs",
	"repos_url": "https://api.github.com/users/tittentei123/repos",
	"events_url": "https://api.github.com/users/tittentei123/events{/privacy}",
	"received_events_url": "https://api.github.com/users/tittentei123/received_events",
	"type": "User",
	"user_view_type": "public",
	"site_admin": false
	}
	],
	"collaborating_teams": [],
	"private_fork": null,
	"comments": 3
}
]
`
