defmodule Fakemail.MixProject do
  use Mix.Project

  def project do
    [
      app: :fakemail,
      version: "0.1.0",
      elixir: "~> 1.18",
      start_permanent: Mix.env() == :prod
    ]
  end

  def application do
    [
      extra_applications: [:logger, :xmerl],
      mod: {Fakemail.Application, []}
    ]
  end
end
