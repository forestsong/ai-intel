# AI Intelligence Weekly Summary — Week of {{.WeekStart}} to {{.WeekEnd}}

> **Report Date:** {{.Date}} (Sunday)  
> **Daily Reports:** {{.DailyReportCount}}  
> **Total Insights:** {{.TotalInsightCount}}

---

## 🎯 Week at a Glance

{{range .WeeklyHighlights}}
### {{.Day}} — {{.Theme}}
{{.Summary}}
{{end}}

---

## 📈 Trending Topics This Week

| Rank | Topic | Mentions | Sentiment |
|------|-------|----------|-----------|
{{range .TrendingTopics}}
| {{.Rank}} | {{.Name}} | {{.Mentions}} | {{.Sentiment}} |
{{end}}

---

## 🔥 Top 5 Insights of the Week

{{range .TopInsights}}
### {{.Number}}. {{.Title}}
**Category:** {{.Category}} | **Source:** {{.Source}}

{{.Content}}

> 📎 [Original Post]({{.SourceURL}})

---
{{end}}

## 📚 Category Breakdown

{{range .CategorySummaries}}
### {{.Name}} ({{.InsightCount}} insights)

{{.Summary}}

**Key Developments:**
{{range .Developments}}
- {{.}}
{{end}}

---
{{end}}

## 🌐 Notable Sources

{{range .NotableSources}}
- **[@{{.Handle}}]({{.ProfileURL}})** — {{.Description}}  
  Insights contributed: {{.InsightCount}}
{{end}}

---

## 🎯 Action Items for Next Week

{{range .ActionItems}}
- [ ] {{.Description}} (Priority: {{.Priority}})
{{end}}

---

## 🏷️ All Tags This Week

{{range .AllTags}}
#{{.}}
{{end}}

---

## 📖 Daily Report Links

{{range .DailyReportLinks}}
- [[{{.Date}}-AI-Intel|{{.FormattedDate}}]] — {{.Theme}}
{{end}}

---

*Weekly summary compiled on {{.CompiledAt}} | Next report: {{.NextReportDate}}*
