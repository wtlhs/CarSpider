#!/usr/bin/env python3
"""
Quick API test for CarSpider
Tests if the gasgoo.com API is accessible and returning data
"""

import requests
import json
import sys

def test_api():
    """Test the gasgoo API"""
    api_url = "https://m.gasgoo.com/News2021/Index.aspx/GetNewsList"

    headers = {
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
        "Accept": "application/json, text/plain, */*",
        "Content-Type": "application/json",
        "Referer": "https://m.gasgoo.com/",
        "Origin": "https://m.gasgoo.com"
    }

    # Test payload for first page
    payload = {
        "classid": "23",
        "isFirstPage": 1,
        "lastArticleId": 0,
        "lastIssueTime": ""
    }

    print("=" * 50)
    print("CarSpider API Connectivity Test")
    print("=" * 50)
    print()

    print("Testing API endpoint:")
    print(f"  URL: {api_url}")
    print(f"  Payload: {json.dumps(payload, ensure_ascii=False)}")
    print()

    try:
        print("Sending request...")
        response = requests.post(api_url, json=payload, headers=headers, timeout=30)

        print(f"Response Status: {response.status_code}")
        print(f"Response Headers: {dict(response.headers)}")
        print()

        if response.status_code == 200:
            print("SUCCESS: API returned 200 OK")
            print()

            try:
                data = response.json()
                print(f"Response JSON keys: {list(data.keys())}")
                print()

                # Try to extract article list
                if 'Data' in data:
                    articles = data['Data']
                    print(f"Articles found: {len(articles)}")
                    print()

                    if articles:
                        print("First 5 articles:")
                        for i, article in enumerate(articles[:5], 1):
                            title = article.get('Title', 'N/A')
                            url = article.get('LinkUrl', 'N/A')
                            print(f"  [{i}] {title}")
                            print(f"      URL: {url}")
                        print()

                        if len(articles) > 5:
                            print(f"  ... and {len(articles) - 5} more")
                        print()

                        # Get last article for pagination info
                        last_article = articles[-1]
                        print("Last article info (for pagination):")
                        print(f"  ArticleID: {last_article.get('ArticleId', 'N/A')}")
                        print(f"  IssueTime: {last_article.get('IssueTime', 'N/A')}")
                        print()

                        print("=" * 50)
                        print("API TEST: PASSED ✓")
                        print("=" * 50)
                        print()
                        print("The API is accessible and returning data.")
                        print("You can now run the full Go crawler.")
                        return True
                    else:
                        print("WARNING: API returned empty data array")
                        print("This could mean:")
                        print("  - No articles in this category")
                        print("  - API structure has changed")
                        return False
                else:
                    print("WARNING: Response does not contain 'Data' key")
                    print(f"Full response: {json.dumps(data, ensure_ascii=False, indent=2)}")
                    return False

            except json.JSONDecodeError as e:
                print(f"ERROR: Failed to parse JSON response: {e}")
                print(f"Response body (first 500 chars):")
                print(response.text[:500])
                return False

        else:
            print(f"ERROR: API returned non-200 status: {response.status_code}")
            print(f"Response body: {response.text[:500]}")
            return False

    except requests.exceptions.Timeout:
        print("ERROR: Request timed out (30 seconds)")
        print("Possible causes:")
        print("  - Network connectivity issues")
        print("  - Firewall blocking the connection")
        print("  - API server is slow or down")
        return False

    except requests.exceptions.ConnectionError as e:
        print(f"ERROR: Connection failed: {e}")
        print("Possible causes:")
        print("  - No internet connection")
        print("  - DNS resolution failed")
        print("  - Website is blocking connections")
        return False

    except Exception as e:
        print(f"ERROR: Unexpected error: {e}")
        return False

if __name__ == "__main__":
    success = test_api()
    sys.exit(0 if success else 1)
