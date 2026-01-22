package main
import(
	"net/http"
	"io"
	"html"
	"encoding/xml"
	"context"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error){
	var feed *RSSFeed
	req, err := http.NewRequestWithContext(ctx , "GET", feedURL, nil) 
	if err != nil{
		return feed, err
	}
	
	req.Header.Set("User-Agent", "Gator")
	client:= http.DefaultClient
	res, err:= client.Do(req)
	if err!=nil{
		return feed, err
	}

	defer res.Body.Close()
	data, err:= io.ReadAll(res.Body)
	if err !=nil{
		return nil, err
	}
	err = xml.Unmarshal(data, &feed)
	if err!=nil{
		return feed, err
	}
	
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)

	for i, item := range feed.Channel.Item{
		feed.Channel.Item[i].Title = html.UnescapeString(item.Title)
		feed.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}
	

	return feed, nil
}

