import { hydrateRoot } from "react-dom/client"
import { Site, type DocPage } from "@/site"
import "./site.css"

const root = document.getElementById("root")
const data = document.getElementById("page-data")
if (root && data?.textContent) {
  const page: DocPage = JSON.parse(data.textContent)
  hydrateRoot(root, <Site page={page} />)
}
