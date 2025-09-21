package main


import (
   "context"
   "encoding/json"
   "fmt"
   "log"
   "time"


   "github.com/chromedp/chromedp"
)


type Job struct {
   Title string `json:"title"`
}


func main() {
   opts := append(chromedp.DefaultExecAllocatorOptions[:],
      chromedp.ExecPath(`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`),
   )


   allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
   defer cancel()


   ctx, cancel := chromedp.NewContext(allocCtx)
   defer cancel()


   url := "https://staff.am/am/"
   var titles []string


   err := chromedp.Run(ctx,
      chromedp.Navigate(url),
      chromedp.WaitVisible(".job-list-item a", chromedp.ByQuery),
      chromedp.Sleep(2*time.Second),
      chromedp.Evaluate(`
         Array.from(document.querySelectorAll('.job-list-item a'))
            .map(el => el.innerText)
      `, &titles),
   )
   if err != nil {
      log.Fatal(err)
   }


   var jobs []Job
   for _, t := range titles {
      if t != "" {
         jobs = append(jobs, Job{Title: t})
      }
   }


   data, _ := json.MarshalIndent(jobs, "", "  ")
   fmt.Println(string(data))
}
