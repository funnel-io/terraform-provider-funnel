---
page_title: "Data source `remote_struct` for each data source type"
subcategory: "Data source setup"
---

# Data source `remote_struct` for each data source type

Each `type` of the `funnel_data_source` resource (e.g., `facebookads` and `adwords`) identifies the account to download data from with either the `remote_id` argument or the `remote_struct` argument, a JSON-encoded string with the fields specified below, for example set with `jsonencode()`.

Required fields in `remote_struct` are marked with a "*".

## Types configured with `remote_id`

### Facebook Ads (`facebookads`)

Facebook Ad Account ID

### TikTok (`tiktok`)

The advertiser ID

### Microsoft Advertising (`bing`)

The ad account ID

### Shopify (`shopify`)

The shop ID

Pattern: `^gid://shopify/[A-Za-z]+/[0-9]+$`

### LinkedIn (`linkedin_api`)

The ad account ID

### Facebook Pages (`facebookpages`)

The page/account ID

### Instagram Insights (`instagraminsights`)

The page/account ID

### Pinterest (`pinterest`)

The advertiser ID

### Google My Business (`googlemybusiness`)

The page ID

Pattern: `^accounts/[0-9]+$`

### Reddit (`reddit`)

The ad account ID

### OpenAI Ads (`openai_ads`)

The ad account ID (determined by the API key)

### Klaviyo (`klaviyo`)

The Klaviyo account ID

### Snapchat (`snapchat`)

The ad account ID

### HubSpot Contacts (`hubspot_contacts`)

The portal ID

### X Ads (`twitter`)

The ad account ID

### HubSpot Deals (`hubspot_deals`)

The portal ID

### LinkedIn Organic (`linkedin_organic`)

The organization ID

### Apple Search Ads (`applesearchads_api`)

Apple Search Ads organization ID

### Criteo (`criteo`)

The advertiser ID

### X Organic (`twitterorganic`)

The account ID

### SEMrush (`semrush`)

The domain

Pattern: `^[a-zA-Z0-9_.\-:~/@?=&#%+ ]{1,2048}$`

### StackAdapt (`stackadapt`)

The advertiser ID

### HubSpot Marketing Email (`hubspot_marketing_email`)

The portal ID

### Spotify Ad Studio (`spotifyads`)

The ad account ID

### TikTok Organic (`tiktok_organic`)

The business ID

### New Search Ads 360 (`searchads360`)

The customer ID

### Taboola (`taboola`)

The ad account ID

### Impact (`impact`)

The advertiser ID

### RTB House (`rtbhouse`)

The advertiser hash

### Awin (`awin`)

The account ID

### HubSpot Companies (`hubspot_companies`)

The portal ID

### Google Merchant Center (`googlemerchantcenter`)

The merchant account ID

### HubSpot Activities (`hubspot_engagements`)

The portal ID

### Pipedrive Deals (`pipedrive_deals`)

The Pipedrive domain URL

Pattern: `^https?://[a-zA-Z0-9_.\-]+\.pipedrive\.com$`

### AppsFlyer (`appsflyer`)

The app ID

### Pinterest Organic (`pinterest_organic`)

The account ID

### Outbrain (`outbrain`)

The marketer/advertiser ID

### CJ Affiliate (`cjaffiliate`)

The advertiser ID

### TikTok Shop (`tiktok_shop`)

The shop ID

### Google Keyword Planner (`googlekeywordplanner`)

The ad account ID

### Salesforce Reports (`salesforce_reports`)

Salesforce report ID

### Naver (`naver`)

The customer ID

### HubSpot Leads (`hubspot_leads`)

The portal ID

### Magento 2 (`magento`)

The store host URL

Pattern: `^[a-zA-Z0-9_.\-:~/]{1,512}$`

### HubSpot Email Events (`hubspot_email_events`)

The portal ID

### Adjust (`adjust`)

The app token

### Mixpanel (`mixpanel`)

Mixpanel project ID

### Quora (`quora`)

The ad account ID

### Salesforce Leads (`salesforce_leads`)

Salesforce organization ID

### Pipedrive Leads (`pipedrive_leads`)

The Pipedrive domain URL

Pattern: `^https?://[a-zA-Z0-9_.\-]+\.pipedrive\.com$`

### Salesforce Opportunities (`salesforce_opportunities`)

Salesforce organization ID

### Idealo (`idealo`)

The shop ID

### Adtraction (`adtraction`)

The program ID

### PriceRunner (`pricerunner`)

The merchant ID

### Seznam (`seznam`)

The user ID

### Tradedoubler (`tradedoubler_api`)

The program ID

### Salesforce Marketing Cloud (`salesforce_marketing_cloud`)

The business unit ID

### Quantcast (`quantcast`)

The account ID

### Nextdoor (`nextdoor`)

The advertiser ID

### Simplifi (`simplifi`)

The organization ID

### Snowflake (`snowflake`)

The fully-qualified table or view identifier (account.database.schema.table)

## Types configured with `remote_struct`

### Google Analytics (`googleanalytics`)

| Field | Type | Description |
| --- | --- | --- |
| `remote_id` | string* | GA4 property ID |
| `remote_parent_id` | string* | The GA4 account ID that owns the property |

### Google Ads (`adwords`)

| Field | Type | Description |
| --- | --- | --- |
| `customerId` | string* | Google Ads Customer ID |
| `mccId` | string | MCC (manager) account ID, if the account is managed |

Remote ID formula: `{{customerId}}`

### Google Search Console (`googlesearchconsole`)

| Field | Type | Description |
| --- | --- | --- |
| `siteUrl` | string* | Site URL or domain |

Remote ID formula: `{{sha256_16 siteUrl}}`

### YouTube (`youtube`)

| Field | Type | Description |
| --- | --- | --- |
| `channelId` | string* | YouTube channel ID |

Remote ID formula: `{{sha256_16 channelId}}`

### MailChimp (`mailchimp_api`)

| Field | Type | Description |
| --- | --- | --- |
| `accountId` | string* | Mailchimp account ID |

Remote ID formula: `{{accountId}}`

### Display & Video 360 (`doubleclick_bidmanager_api`)

| Field | Type | Description |
| --- | --- | --- |
| `connectionLevel` | (advertiser \| partner \| custom)* |  |
| `advertiserId` | string |  |
| `partnerId` | string |  |
| `reportId` | string |  |

Remote ID formula: `{{#ifEq connectionLevel "advertiser"}}{{advertiserId}}{{else}}{{#ifEq connectionLevel "partner"}}{{partnerId}}{{else}}{{reportId}}{{/ifEq}}{{/ifEq}}`

### Campaign Manager 360 (`doubleclick_campaignmanager_api`)

| Field | Type | Description |
| --- | --- | --- |
| `reportType` | (account \| advertiser \| custom \| metadata)* |  |
| `profileId` | string* |  |
| `advertiserId` | string |  |
| `reportId` | string |  |

Remote ID formula: `{{#ifEq reportType "advertiser"}}{{advertiserId}}{{else}}{{#ifEq reportType "custom"}}{{reportId}}{{else}}{{profileId}}{{/ifEq}}{{/ifEq}}`

### Amazon Ads (`amazonadvertising`)

| Field | Type | Description |
| --- | --- | --- |
| `profileId` | string* | Advertising API profile ID |
| `accountType` | (vendor \| seller)* | Account type |
| `region` | (eu \| us \| far_east)* | API region for the account |

Remote ID formula: `{{profileId}}`

### Amazon Seller Central (`amazonsellingpartner`)

| Field | Type | Description |
| --- | --- | --- |
| `sellingPartnerId` | string* | The selling partner ID |
| `marketplaceId` | string | The Amazon marketplace ID |
| `sourceLevel` | (marketplace \| seller)* | Source level: marketplace or seller |
| `report` | (orders \| order_item_details \| sales_and_traffic \| sales_and_traffic_by_asin \| sales_and_traffic_by_sku \| returns \| all_listings \| fba_amazon_fulfilled_inventory \| fba_manage_inventory \| fba_manage_inventory_health \| fba_stranded_inventory \| fba_storage_fees \| fba_long_term_storage_fees \| settlement \| fba_returns \| fba_removal_order_detail \| fba_removal_shipment_detail \| financial_events \| fba_fee_preview \| referral_fee_preview \| inventory_ledger) | The report type |

Remote ID formula: `{{#ifEq sourceLevel "marketplace"}}{{sellingPartnerId}}-{{marketplaceId}}{{else}}{{sellingPartnerId}}{{/ifEq}}`

### Google Trends (`googletrends`)

| Field | Type | Description |
| --- | --- | --- |
| `keyword_1` | string* | First search term to track |
| `keyword_2` | string | Second search term to track |
| `keyword_3` | string | Third search term to track |
| `keyword_4` | string | Fourth search term to track |
| `keyword_5` | string | Fifth search term to track |

### Amazon DSP (`amazon_dsp`)

| Field | Type | Description |
| --- | --- | --- |
| `region` | (us \| eu \| farEast)* | API region for the account |
| `advertiserId` | string* | Advertiser account identifier |
| `profileId` | string | Advertising API profile ID |
| `managerAccountId` | string | Manager account identifier |

Remote ID formula: `{{advertiserId}}`

### The Trade Desk (`thetradedesk`)

| Field | Type | Description |
| --- | --- | --- |
| `partnerId` | string | Partner account ID |
| `advertiserId` | string | Advertiser account identifier |
| `templateId` | string | Custom report template ID selected at connect time |

Remote ID formula: `{{#if advertiserId}}{{advertiserId}}{{else}}{{partnerId}}{{/if}}`

### CallRail (`callrail`)

| Field | Type | Description |
| --- | --- | --- |
| `sourceLevel` | (account \| company)* | Data hierarchy level |
| `callrailAccountId` | string* | CallRail account ID |
| `callrailCompanyId` | string | CallRail company ID within the account |

Remote ID formula: `{{#ifEq sourceLevel "account"}}{{callrailAccountId}}{{else}}{{callrailCompanyId}}{{/ifEq}}`

### Adobe Analytics 2.0 (`adobeanalytics2`)

| Field | Type | Description |
| --- | --- | --- |
| `reportId` | string* | Adobe Analytics report suite ID |
| `companyId` | string* | Adobe Analytics company/organization ID |

Remote ID formula: `{{reportId}}`

### Amazon Vendor Central (`amazonvendorcentral`)

| Field | Type | Description |
| --- | --- | --- |
| `countryCode` | string* | Marketplace country code (e.g. US, DE, JP) |
| `region` | string* | Amazon SP-API region endpoint |
| `sellingPartnerId` | string* | Amazon Selling Partner ID |
| `marketplaceId` | string* | Amazon marketplace ID (e.g. ATVPDKIKX0DER) |

Remote ID formula: `{{sellingPartnerId}}-{{marketplaceId}}`

### Adform (`adform_api`)

| Field | Type | Description |
| --- | --- | --- |
| `allAdvertisers` | bool | Fetch data across all advertisers under this account |
| `entityId` | string* | Advertiser ID or OIDC subject ID for all-advertisers mode |

Remote ID formula: `{{entityId}}`

### Yahoo Japan Search (`yahoo_japan_search`)

| Field | Type | Description |
| --- | --- | --- |
| `remote_id` | string* | The ad account ID |
| `remote_parent_id` | string* | The base account ID |

### Yahoo Ad Tech (`brightrolldsp`)

| Field | Type | Description |
| --- | --- | --- |
| `advertiserId` | string* | The advertiser ID |
| `timezone` | string | Advertiser timezone (e.g. America/New_York) |

Remote ID formula: `{{advertiserId}}`

### Matomo (`matomo`)

| Field | Type | Description |
| --- | --- | --- |
| `url` | string* | Matomo instance URL |
| `idsite` | string* | Matomo site ID |

Remote ID formula: `{{url}}/{{idsite}}`

### Kelkoo (`kelkoo`)

| Field | Type | Description |
| --- | --- | --- |
| `campaignId` | string* | The campaign ID |
| `country` | string* | The campaign country |

Remote ID formula: `{{campaignId}}`

### Partnerize (`partnerize`)

| Field | Type | Description |
| --- | --- | --- |
| `remote_id` | string* | The ad account ID |
| `remote_parent_id` | string* | The application ID |

### Yahoo Japan YDN (`yahoo_japan_ydn`)

| Field | Type | Description |
| --- | --- | --- |
| `remote_id` | string* | The ad account ID |
| `remote_parent_id` | string* | The base account ID |

### HubSpot Custom Objects (`hubspot_custom_objects`)

| Field | Type | Description |
| --- | --- | --- |
| `portalId` | string* | HubSpot portal/account ID |
| `objectTypeId` | string* | Custom object schema type ID |

Remote ID formula: `{{portalId}}-{{objectTypeId}}`

### Yandex Direct (`yandex`)

| Field | Type | Description |
| --- | --- | --- |
| `clientId` | string* | Client account ID |
| `clientType` | (SUBCLIENT \| CLIENT \| AGENCY) | Client type (client, sub client or agency) |
| `subAccountId` | string | Sub-account ID for agency clients |

Remote ID formula: `{{clientId}}`

## Types that are not supported

- Google Sheets (`googlesheets`)
- File Import (`selfservicefileimport`)
