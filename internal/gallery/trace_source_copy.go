package gallery

// Sample patches from the pinned MIT-licensed Trace guide.
var traceGuideCommitFiles = []struct {
	path                 string
	added                bool
	additions, deletions int
	diff                 string
}{
	{"app/login/page.tsx", false, 2, 2, `@@ -14,7 +14,7 @@ export default async function LoginPage({
   searchParams,
 }) {
   const { next } = await searchParams
-  const redirectTo =
-    next && next.startsWith("/") ? next : "/"
+  const redirectTo = safeRedirect(next)
+
   return <LoginForm redirectTo={redirectTo} />
 }`},
	{"lib/auth/redirect.ts", true, 7, 0, `@@ -0,0 +1,7 @@
+export function safeRedirect(next: string | undefined) {
+  if (!next || !next.startsWith("/") || next.startsWith("//")) {
+    return "/"
+  }
+
+  return next
+}`},
}
