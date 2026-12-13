# Contributing

Wow, we really appreciate that you even looked at this section! We are trying to make the worlds best atomic building blocks for financial services that accelerate innovation in banking and we need your help!

You only have a fresh set of eyes once! The easiest way to contribute is to give feedback on the documentation that you are reading right now. This can be as simple as sending a message to our Google Group with your feedback or updating the markdown in this documentation and issuing a pull request.

Stability is the hallmark of any good software. If you find an edge case that isn't handled please open an GitHub issue with the example data so that we can make our software more robust for everyone. We also welcome pull requests if you want to get your hands dirty.

Have a use case that we don't handle; or handle well! Start the discussion on our Google Group or open a GitHub Issue. We want to make the project meet the needs of the community and keeps you using our code.

Please review our [Code of Conduct](CODE_OF_CONDUCT.md) to ensure you agree with the values of this project.

We use GitHub to manage reviews of pull requests.

* If you have a trivial fix or improvement, go ahead and create a pull
  request, addressing (with `@...`) one or more of the maintainers
  (see [AUTHORS.md](AUTHORS.md)) in the description of the pull request.

* If you plan to do something more involved, first propose your ideas
  in a Github issue. This will avoid unnecessary work and surely give
  you and us a good deal of inspiration.

* Relevant coding style guidelines are the [Go Code Review
  Comments](https://go.dev/wiki/CodeReviewComments)
  and the _Formatting and style_ section of Peter Bourgon's [Go: Best
  Practices for Production
  Environments](https://peter.bourgon.org/go-in-production/#formatting-and-style).

* When in doubt follow the [Go Proverbs](https://go-proverbs.github.io/)

## Getting the code

We recommend using additional git remote's for pushing/pulling code. This project uses [Go Modules](https://go.dev/blog/using-go-modules), so you can clone it to any directory.

To pull our source code run:

```
$ git clone https://github.com/moov-io/imagecashletter.git
$ cd imagecashletter
```

Then, add your (or another user's) fork.

```
$ git remote add $user https://github.com/$user/imagecashletter.git

$ git fetch $user
```

Now, feel free to branch and push (`git push $user $branch`) to your remote and send us Pull Requests!
  
## Pull Requests

A good quality PR will have the following characteristics:

* It will be a complete piece of work that adds value in some way.
* It will have a title that reflects the work within, and a summary that helps to understand the context of the change.
* There will be well written commit messages, with well crafted commits that tell the story of the development of this work.
* Ideally it will be small and easy to understand. Single commit PRs are usually easy to submit, review, and merge.
* The code contained within will meet the best practices set by the team wherever possible.
* The code is able to be merged.
* A PR does not end at submission though. A code change is not made until it is merged and used in production.

A good PR should be able to flow through a peer review system easily and quickly.

Our build pipeline uses [GitHub Actions](https://github.com/moov-io/imagecashletter/actions) to enforce many tools that you should add to your editor before issuing a pull request. Learn more about these tools on our [Go Report card](https://goreportcard.com/report/github.com/moov-io/imagecashletter)

## Benchmarks and Profiling 

To Be Done

**Write:**

github.com/moov-io/ach/cmd/writeImageCashLetter

main.go will create an Image Cash Letter file with 4 cash letters each containing 4 bundles with 1250 check detail records 

A custom path can be used by defining fPath ( e.g. -fPath=github.com/moov-io/_directory_ )

Benchmark 


```bash

```

Profiling


```bash

```

**Read:**

```bash

```

Use fPath to define the file to be read ( e.g. -fPath=github.com/moov-io/imagecashletter/cmd/readImageCashLetter/_filename_ )

Benchmark 

```bash

```
Profiling

```bash

```

## References 

* [Wikipeda: Check 21 Act](https://en.wikipedia.org/wiki/Check_21_Act)
* [Federal Reserve Bank](https://www.frbservices.org/financial-services/check/check21.html)

## Format Specification

* [ImageCAshLetter File Formatting](https://www.frbservices.org/binaries/content/assets/crsocms/financial-services/check/setup/frb-x937-standards-reference.pdf)

## Inspiration 
